package main

import (
	"errors"
	"io"
	"net/http"
	"time"
)

type recordView struct {
	record
	ReceivedAt time.Time
}

func hostPage(w http.ResponseWriter, r *http.Request, inv inventory) {
	machineID := r.PathValue("machine_id")
	if r.URL.Query().Get("format") == "jsonl" {
		hostRecordLines(w, r, inv, machineID)
		return
	}
	h, err := inv.host(r.Context(), machineID)
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		inventoryError(w, "reading host "+machineID, err)
		return
	}
	records, err := inv.records(r.Context(), machineID)
	if err != nil {
		inventoryError(w, "reading host "+machineID, err)
		return
	}
	render(w, "host.html", map[string]any{
		"Title": h.Host, "Nav": "",
		"MachineID": machineID, "Host": h.Host, "Records": recordViews(records, h.Records),
	})
}

// recordViews gives each record when it was received, which the record as
// the host sent it cannot tell.
func recordViews(records []record, times []recordTime) []recordView {
	received := map[[2]string]time.Time{}
	for _, t := range times {
		received[[2]string{t.Producer, t.Kind}] = t.ReceivedAt
	}
	var views []recordView
	for _, rec := range records {
		views = append(views, recordView{record: rec, ReceivedAt: received[[2]string{rec.Producer, rec.Kind}]})
	}
	return views
}

// hostRecordLines passes on a host's records as the inventory sends them.
// From here, not by a link to the inventory: a browser that reaches the
// pages may not reach it.
func hostRecordLines(w http.ResponseWriter, r *http.Request, inv inventory, machineID string) {
	body, err := inv.recordLines(r.Context(), machineID)
	if err != nil {
		inventoryError(w, "reading host "+machineID, err)
		return
	}
	defer body.Close()
	w.Header().Set("Content-Type", "application/jsonl")
	io.Copy(w, body)
}
