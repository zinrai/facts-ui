package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// hostView is the page of a host as its template fills it in.
type hostView struct {
	frame
	Host      string
	MachineID string
	Records   []recordView
}

// recordView is a record with when it was received, which the record as
// the host sent it cannot tell. Anchor is where the page's list of records
// links to it.
type recordView struct {
	Anchor    string
	Kind      string
	Producer  string
	Version   string
	Schema    string
	Generated timeView
	Received  timeView
	Data      valueView
}

func hostURL(machineID string) string {
	return "/hosts/" + url.PathEscape(machineID)
}

func hostPage(w http.ResponseWriter, r *http.Request, inv inventory) {
	machineID := r.PathValue("machine_id")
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
	render(w, "host.html", hostView{
		frame: newFrame(h.Host, noLink), Host: h.Host, MachineID: machineID,
		Records: recordViews(records, h.Records),
	})
}

func recordViews(records []record, times []recordTime) []recordView {
	received := map[[2]string]time.Time{}
	for _, t := range times {
		received[[2]string{t.Producer, t.Kind}] = t.ReceivedAt
	}
	var views []recordView
	for _, rec := range records {
		views = append(views, recordView{
			Anchor: rec.Producer + "." + rec.Kind, Kind: rec.Kind,
			Producer: rec.Producer, Version: rec.ProducerVersion, Schema: fmt.Sprintf("kind version %d", rec.KindVersion),
			Generated: viewTime(rec.GeneratedAt), Received: viewTime(received[[2]string{rec.Producer, rec.Kind}]),
			Data: viewValue(rec.Data),
		})
	}
	return views
}
