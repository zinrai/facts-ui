package main

import (
	"strings"
	"testing"
)

func TestHostPageShowsARecordInTheOrderItsProducerWrote(t *testing.T) {
	h := mustHandler(t, map[string]string{
		"/api/hosts/" + hostA: `{"machine_id":"` + hostA + `","host":"web-tokyo-001","records":[
			{"producer":"hostfacts","kind":"dmi","generated_at":"2026-12-01T00:00:00Z","received_at":"2026-12-01T00:00:05Z"}]}`,
		"/api/records?machine_id=" + hostA: `{"kind":"dmi","kind_version":1,"host":"web-tokyo-001","machine_id":"` + hostA +
			`","generated_at":"2026-12-01T00:00:00Z","producer":"hostfacts","producer_version":"0.1.0","data":{"vendor":"Dell Inc.","product":"PowerEdge R650"}}` + "\n",
	})

	page := get(t, h, "/hosts/"+hostA)

	vendor, product := strings.Index(page, "<th>vendor</th>"), strings.Index(page, "<th>product</th>")
	if vendor < 0 || product < vendor {
		t.Errorf("page does not show vendor before product:\n%s", page)
	}
}
