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
	return inventory{base: strings.TrimSuffix(given, "/"), client: &http.Client{Timeout: 60 * time.Second}}, nil
}

type hostSummary struct {
	MachineID       string     `json:"machine_id"`
	Host            string     `json:"host"`
	LastGeneratedAt time.Time  `json:"last_generated_at"`
	LastReceivedAt  time.Time  `json:"last_received_at"`
	Records         int        `json:"records"`
	OldestRecord    recordTime `json:"oldest_record"`
}

type hostDetail struct {
	MachineID string       `json:"machine_id"`
	Host      string       `json:"host"`
	Records   []recordTime `json:"records"`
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
	Host            string    `json:"host"`
	MachineID       string    `json:"machine_id"`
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
// what names a host: the row itself is on the search page, and what a
// host has of its own on the host's.
type found struct {
	Hosts []foundHost `json:"hosts"`
}

type foundHost struct {
	MachineID string `json:"machine_id"`
	Host      string `json:"host"`
}

var errNotFound = errors.New("not found")

// errBusy is the inventory serving as many requests that read much as it
// serves at once. Nothing is wrong with the request, and it may be made
// again.
var errBusy = errors.New("the inventory is busy")

// refusedError is what the inventory said when it refused a request. It is
// for the person who asked: what may be asked is the inventory's to say,
// and the pages do not repeat its rules.
type refusedError string

func (e refusedError) Error() string {
	return string(e)
}

// matchQuery is a value and how to match it as the inventory takes them.
func matchQuery(name, value, match string) string {
	v := url.Values{}
	v.Set(name, value)
	v.Set("match", match)
	return v.Encode()
}

func (inv inventory) search(ctx context.Context, q, match string) (searchResult, error) {
	var res searchResult
	err := inv.getJSON(ctx, "/api/search?"+matchQuery("q", q, match), &res)
	return res, err
}

// hostsBehind is the first n hosts with a record generated before a time,
// those with the record generated longest ago first. The inventory picks
// and orders them, not the page: it has the index, and the hosts that are
// behind are few among those it would otherwise send.
func (inv inventory) hostsBehind(ctx context.Context, before time.Time, n int) ([]hostSummary, error) {
	var hosts []hostSummary
	q := url.Values{"oldest_before": {before.UTC().Format(time.RFC3339)}, "limit": {strconv.Itoa(n)}}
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

// found follows a search row's URL as the inventory gave it.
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

// get returns the body of a 200. Anything else is an error that names the
// path and what the inventory said.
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
