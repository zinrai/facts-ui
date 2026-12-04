package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// foundRow is where the inventory names a row's hosts. Only such a URL is
// followed: the page must not fetch whatever path a visitor types.
const foundRow = "/api/found?"

func foundPageURL(row, format string) string {
	v := url.Values{}
	v.Set("row", row)
	if format != "" {
		v.Set("format", format)
	}
	return "/found?" + v.Encode()
}

// foundPage shows the hosts a search row describes, as a page or, for
// handing to other tools, as host names or CSV.
func foundPage(w http.ResponseWriter, r *http.Request, inv inventory) {
	row := r.URL.Query().Get("row")
	if !strings.HasPrefix(row, foundRow) {
		http.Error(w, "row must be the found of a search row", http.StatusBadRequest)
		return
	}
	f, err := inv.found(r.Context(), row)
	if err != nil {
		inventoryError(w, "reading hosts", err)
		return
	}
	switch r.URL.Query().Get("format") {
	case "txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(hostNames(f.Hosts)))
	case "csv":
		writeHostsCSV(w, f.Hosts, f.PerHost)
	default:
		render(w, "found.html", f.view(row))
	}
}

// foundView is the page of a search row's hosts as its template fills it
// in. Own tells which properties every host has its own of, when there
// are any; their values are with the hosts.
type foundView struct {
	frame
	Kind      string
	Producer  string
	Heading   string
	How       string
	Q         string
	SearchURL string
	Object    valueView
	Own       []ownView
	Columns   []string
	Hosts     []foundHostView
	Names     string
	TextURL   string
	CSVURL    string
}

type ownView struct {
	Keys []string
}

type foundHostView struct {
	hostLink
	MachineID string
	Own       []string
	Generated timeView
	Received  timeView
}

func haveThis(hosts int) string {
	if hosts == 1 {
		return "1 host has this"
	}
	return fmt.Sprintf("%d hosts have this", hosts)
}

func (f found) view(row string) foundView {
	v := foundView{
		frame: newFrame(f.Kind+" from "+f.Producer, searchURL), Kind: f.Kind, Producer: f.Producer,
		Heading: haveThis(len(f.Hosts)),
		How:     matchPhrase(f.Match), Q: f.Q, SearchURL: asked{Q: f.Q, Match: f.Match}.url(),
		Object: viewValue(f.Object), Columns: f.PerHost,
		Names: hostNames(f.Hosts), TextURL: foundPageURL(row, "txt"), CSVURL: foundPageURL(row, "csv"),
	}
	if len(f.PerHost) > 0 {
		v.Own = []ownView{{Keys: f.PerHost}}
	}
	for _, h := range f.Hosts {
		v.Hosts = append(v.Hosts, foundHostView{hostLink: hostLink{URL: hostURL(h.MachineID), Host: h.Host},
			MachineID: h.MachineID, Own: h.ownValues(f.PerHost),
			Generated: viewTime(h.GeneratedAt), Received: viewTime(h.ReceivedAt)})
	}
	return v
}

// hostNames lists one host name a line, as ansible --limit @FILE reads it.
func hostNames(hosts []foundHost) string {
	var b strings.Builder
	for _, h := range hosts {
		b.WriteString(h.Host)
		b.WriteByte('\n')
	}
	return b.String()
}

func writeHostsCSV(w http.ResponseWriter, hosts []foundHost, perHost []string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hosts.csv"`)
	cw := csv.NewWriter(w)
	cw.Write(slices.Concat([]string{"host", "machine_id", "generated_at", "received_at"}, perHost))
	for _, h := range hosts {
		row := []string{h.Host, h.MachineID, h.GeneratedAt.Format(time.RFC3339), h.ReceivedAt.Format(time.RFC3339)}
		cw.Write(append(row, h.ownValues(perHost)...))
	}
	cw.Flush()
}

// ownValues are the host's values of the row's per-host properties, in
// their order.
func (h foundHost) ownValues(perHost []string) []string {
	var values []string
	for _, k := range perHost {
		values = append(values, h.Own[k])
	}
	return values
}
