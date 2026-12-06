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
		inventoryError(w, "reading the hosts of a row", err)
		return
	}
	switch len(f.Hosts) {
	case 0:
		http.Error(w, gone, http.StatusNotFound)
	case 1:
		http.Redirect(w, r, hostURL(f.Hosts[0].MachineID), http.StatusSeeOther)
	default:
		writeHostsCSV(w, f.Hosts)
	}
}

// writeHostsCSV writes the hosts by name with their machine_id, the same
// two columns whatever the row: a name alone does not tell two hosts of
// one name apart, as a reinstalled host leaves. The names are written as
// they are, not guarded against a spreadsheet that reads one as a
// formula: the file is what hands the hosts to another tool, which needs
// the names unchanged.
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
