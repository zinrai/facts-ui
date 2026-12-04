package main

import (
	"encoding/csv"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// foundRow is where the inventory names a row's hosts. Only such a URL is
// followed: the pages must not fetch whatever path a visitor types.
const foundRow = "/api/found?"

// foundURL is where the hosts of a search row are handed out, in a
// format. The row's URL in the inventory is carried whole, not taken
// apart: what names a row is the inventory's to change.
func foundURL(row, format string) string {
	return "/found?" + url.Values{"row": {row}, "format": {format}}.Encode()
}

// foundHosts hands the hosts of a search row to other tools, as host
// names or CSV. No page of them: a row may have every host there is, and
// what is done with them is done by a tool that takes a file.
func foundHosts(w http.ResponseWriter, r *http.Request, inv inventory) {
	row, format := r.URL.Query().Get("row"), r.URL.Query().Get("format")
	if !strings.HasPrefix(row, foundRow) {
		http.Error(w, "row must be the found of a search row", http.StatusBadRequest)
		return
	}
	if format != "txt" && format != "csv" {
		http.Error(w, "format is txt or csv", http.StatusBadRequest)
		return
	}
	f, err := inv.found(r.Context(), row)
	if err != nil {
		inventoryError(w, "reading hosts", err)
		return
	}
	if format == "csv" {
		writeHostsCSV(w, f.Hosts, f.PerHost)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(hostNames(f.Hosts)))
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

// writeHostsCSV writes each host with its own values of the row's
// per-host properties, as a server's serial: what a line of host names
// cannot carry.
func writeHostsCSV(w http.ResponseWriter, hosts []foundHost, perHost []string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hosts.csv"`)
	cw := csv.NewWriter(w)
	cw.Write(slices.Concat([]string{"host", "machine_id"}, perHost))
	for _, h := range hosts {
		cw.Write(append([]string{h.Host, h.MachineID}, h.ownValues(perHost)...))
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
