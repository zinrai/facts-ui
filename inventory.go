package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// inventory is the facts-inventory the pages read from, through its HTTP
// API alone: the pages are one of its clients, and know nothing of how it
// keeps the records.
type inventory struct {
	base   string
	client *http.Client
}

// newInventory is the inventory at a URL, the one the paths of its API
// are added to. A URL with a query or a fragment is refused: a path
// added after one is part of it, and every request would ask the
// inventory for its first page.
func newInventory(given string) (inventory, error) {
	u, err := url.Parse(given)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return inventory{}, fmt.Errorf("%q is not an http or https URL", given)
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return inventory{}, fmt.Errorf("%q has a query or a fragment; give the URL the API's paths are added to", given)
	}
	return inventory{base: strings.TrimSuffix(given, "/"), client: &http.Client{Timeout: inventoryWait}}, nil
}

// inventoryWait is how long the inventory may take to answer, body
// included. Without it a page would wait on an inventory that answers no
// more for as long as its reader does.
const inventoryWait = 60 * time.Second

type hostSummary struct {
	MachineID      string     `json:"machine_id"`
	Host           string     `json:"host"`
	LastReceivedAt time.Time  `json:"last_received_at"`
	Records        int        `json:"records"`
	OldestRecord   recordTime `json:"oldest_record"`
}

type hostDetail struct {
	Host    string       `json:"host"`
	Records []recordTime `json:"records"`
}

type recordTime struct {
	Producer    string    `json:"producer"`
	Kind        string    `json:"kind"`
	GeneratedAt time.Time `json:"generated_at"`
	ReceivedAt  time.Time `json:"received_at"`
}

type record struct {
	Kind            string    `json:"kind"`
	KindVersion     int       `json:"kind_version"`
	GeneratedAt     time.Time `json:"generated_at"`
	Producer        string    `json:"producer"`
	ProducerVersion string    `json:"producer_version"`
	Data            node      `json:"data"`
}

type searchResult struct {
	Rows      []searchRow `json:"rows"`
	Truncated bool        `json:"truncated"`
}

// searchRow is an object the hosts sent that has the value, with how
// many sent the identical one. Found is the URL of the row's hosts in the
// inventory.
type searchRow struct {
	Producer string `json:"producer"`
	Kind     string `json:"kind"`
	Object   node   `json:"object"`
	Hosts    int    `json:"hosts"`
	Found    string `json:"found"`
}

// found is the hosts of a search row. Of what the inventory answers, only
// the hosts: the row itself is on the search page.
type found struct {
	Hosts []foundHost `json:"hosts"`
}

type foundHost struct {
	MachineID string `json:"machine_id"`
	Host      string `json:"host"`
}

var errNotFound = errors.New("not found")

// errBusy is the inventory answering 503: nothing is wrong with the
// request, and it may be made again.
var errBusy = errors.New("the inventory is busy")

// refusedError is what the inventory said when it refused a request. It is
// for the person who asked: what may be asked is the inventory's to say,
// and the pages do not repeat its rules.
type refusedError string

func (e refusedError) Error() string {
	return string(e)
}

func (inv inventory) search(ctx context.Context, q, match string) (searchResult, error) {
	var res searchResult
	err := inv.getJSON(ctx, "/api/search?"+url.Values{"q": {q}, "match": {match}}.Encode(), &res)
	return res, err
}

// hostsSilent is the first n hosts that sent nothing since a time, the
// one that sent longest ago first.
func (inv inventory) hostsSilent(ctx context.Context, since time.Time, n int) ([]hostSummary, error) {
	var hosts []hostSummary
	q := url.Values{"received_before": {since.UTC().Format(time.RFC3339)}, "limit": {strconv.Itoa(n)}}
	err := inv.getJSON(ctx, "/api/hosts?"+q.Encode(), &hosts)
	return hosts, err
}

// hostsBehind is the first n hosts that sent since a time and have a
// record generated before it, those with the record generated longest
// ago first. The inventory picks and orders them, as it does the silent
// ones, not the page: a page that did would have to be sent every host,
// and one that set the two apart in what it was sent would show no
// silent host among many that are behind.
func (inv inventory) hostsBehind(ctx context.Context, since time.Time, n int) ([]hostSummary, error) {
	var hosts []hostSummary
	at := since.UTC().Format(time.RFC3339)
	q := url.Values{"oldest_before": {at}, "received_since": {at}, "limit": {strconv.Itoa(n)}}
	err := inv.getJSON(ctx, "/api/hosts?"+q.Encode(), &hosts)
	return hosts, err
}

// hostsNamed is the first n hosts of a name, by name. Not all of them:
// a page shows only so many, and the rest would be read for nothing.
func (inv inventory) hostsNamed(ctx context.Context, name, match string, n int) ([]hostSummary, error) {
	var hosts []hostSummary
	q := url.Values{"host": {name}, "match": {match}, "limit": {strconv.Itoa(n)}}
	err := inv.getJSON(ctx, "/api/hosts?"+q.Encode(), &hosts)
	return hosts, err
}

func (inv inventory) host(ctx context.Context, machineID string) (hostDetail, error) {
	var h hostDetail
	err := inv.getJSON(ctx, "/api/hosts/"+url.PathEscape(machineID), &h)
	return h, err
}

func (inv inventory) found(ctx context.Context, row string) (found, error) {
	var f found
	err := inv.getJSON(ctx, row, &f)
	return f, err
}

func (inv inventory) records(ctx context.Context, machineID string) ([]record, error) {
	body, err := inv.get(ctx, "/api/records?machine_id="+url.QueryEscape(machineID))
	if err != nil {
		return nil, err
	}
	defer body.Close()
	var records []record
	dec := json.NewDecoder(body)
	for dec.More() {
		var r record
		if err := dec.Decode(&r); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

func (inv inventory) getJSON(ctx context.Context, path string, v any) error {
	body, err := inv.get(ctx, path)
	if err != nil {
		return err
	}
	defer body.Close()
	if err := json.NewDecoder(body).Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// get returns the body of a 200, for the caller to close. What else the
// inventory answers is told apart here, once, so that every page tells a
// person the same of it: not found, busy, refused, or failed.
func (inv inventory) get(ctx context.Context, path string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, inv.base+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := inv.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusOK {
		return resp.Body, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if resp.StatusCode == http.StatusServiceUnavailable {
		return nil, errBusy
	}
	if resp.StatusCode == http.StatusBadRequest {
		said, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, refusedError(strings.TrimSpace(string(said)))
	}
	said, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return nil, fmt.Errorf("%s: %s: %s", path, resp.Status, strings.TrimSpace(string(said)))
}
