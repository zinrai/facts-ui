package main

import (
	"encoding/csv"
	"net/http"
	"net/url"
	"strings"
)

// foundRow is where the inventory names a row's hosts. Only such a URL is
// followed: the pages must not fetch whatever path a visitor types.
const foundRow = "/api/found?"

// foundURL is where the count of a search row leads. The row's URL in the
// inventory is carried whole, not taken apart: what names a row is the
// inventory's to change.
func foundURL(row string) string {
	return "/found?" + url.Values{"row": {row}}.Encode()
}

// foundHosts leads from a search row to its hosts: to the page of the
// one host, or to a file of them when they are several. No page of
// several: a row may have every host there is, and a page of them is
// what a person presses and a server pays for. By the hosts the row has
// now, not by the count the search showed: they may have changed since.
func foundHosts(w http.ResponseWriter, r *http.Request, inv inventory) {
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
	leadToHosts(w, r, f.Hosts)
}

// namedURL is where the count of a row of host names leads.
func namedURL(name string) string {
	return "/named?" + url.Values{"host": {name}}.Encode()
}

// namedHosts leads from a host name to the hosts of that name, as
// foundHosts leads from a search row to its hosts: a name is a row whose
// hosts are nearly always one, and two when a reinstalled host left its
// machine_id of before behind.
func namedHosts(w http.ResponseWriter, r *http.Request, inv inventory) {
	named, err := inv.hostsNamed(r.Context(), r.URL.Query().Get("host"), "is")
	if err != nil {
		inventoryError(w, "reading hosts", err)
		return
	}
	var hosts []foundHost
	for _, h := range named {
		hosts = append(hosts, foundHost{MachineID: h.MachineID, Host: h.Host})
	}
	leadToHosts(w, r, hosts)
}

// leadToHosts answers where a count leads: by how many the hosts are, and
// by nothing else.
func leadToHosts(w http.ResponseWriter, r *http.Request, hosts []foundHost) {
	switch len(hosts) {
	case 0:
		http.Error(w, "no host has this any more; search again", http.StatusNotFound)
	case 1:
		http.Redirect(w, r, hostURL(hosts[0].MachineID), http.StatusSeeOther)
	default:
		writeHostsCSV(w, hosts)
	}
}

// writeHostsCSV writes the hosts by name with their machine_id, the same
// two columns whatever the row: a name alone does not tell two hosts of
// one name apart, as a reinstalled host leaves, and what each host has of
// its own is on its page.
func writeHostsCSV(w http.ResponseWriter, hosts []foundHost) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="hosts.csv"`)
	cw := csv.NewWriter(w)
	cw.Write([]string{"host", "machine_id"})
	for _, h := range hosts {
		cw.Write([]string{h.Host, h.MachineID})
	}
	cw.Flush()
}
