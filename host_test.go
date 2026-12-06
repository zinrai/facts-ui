package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// hostOf is the inventory's answers for hostA: when its records were
// received, and the records, each a line.
func hostOf(times string, records ...string) map[string]string {
	return map[string]string{
		"/api/hosts/" + hostA:              `{"machine_id":"` + hostA + `","host":"web-tokyo-001","records":[` + times + `]}`,
		"/api/records?machine_id=" + hostA: strings.Join(records, "\n") + "\n",
	}
}

func recordOf(producer, kind, data string) string {
	return `{"kind":"` + kind + `","kind_version":1,"host":"web-tokyo-001","machine_id":"` + hostA +
		`","generated_at":"2026-12-01T00:00:00Z","producer":"` + producer + `","producer_version":"0.1.0","data":` + data + `}`
}

func receivedOf(producer, kind, at string) string {
	return `{"producer":"` + producer + `","kind":"` + kind + `","generated_at":"2026-12-01T00:00:00Z","received_at":"` + at + `"}`
}

func TestHostPageShowsARecordInTheOrderItsProducerWrote(t *testing.T) {
	h := mustHandler(t, hostOf(receivedOf("hostfacts", "dmi", "2026-12-01T00:00:05Z"),
		recordOf("hostfacts", "dmi", `{"vendor":"Dell Inc.","product":"PowerEdge R650"}`)))

	page := get(t, h, "/hosts/"+hostA)

	vendor, product := strings.Index(page, "<th>vendor</th>"), strings.Index(page, "<th>product</th>")
	if vendor < 0 || product < vendor {
		t.Errorf("page does not show vendor before product:\n%s", page)
	}
}

func TestHostPageShowsEveryRecordWithWhenItWasReceived(t *testing.T) {
	h := mustHandler(t, hostOf(
		receivedOf("hostfacts", "dmi", "2026-12-01T00:00:05Z")+","+receivedOf("hostfacts-dpkg", "dpkg", "2026-12-02T00:00:07Z"),
		recordOf("hostfacts", "dmi", `{"vendor":"Dell Inc."}`),
		recordOf("hostfacts-dpkg", "dpkg", `{"packages":[{"name":"openssl","version":"3.0.1"}]}`)))

	page := get(t, h, "/hosts/"+hostA)

	mustHave(t, page,
		`<td><a href="#hostfacts.dmi">dmi</a></td><td>hostfacts 0.1.0</td>`, `title="2026-12-01T00:00:05Z"`,
		`<td><a href="#hostfacts-dpkg.dpkg">dpkg</a></td><td>hostfacts-dpkg 0.1.0</td>`, `title="2026-12-02T00:00:07Z"`,
		`<section class="record" id="hostfacts-dpkg.dpkg">`,
		`<thead><tr><th>name</th><th>version</th></tr></thead>`, `<tr><td>openssl</td><td>3.0.1</td></tr>`)
	if strings.Index(page, `id="hostfacts.dmi"`) > strings.Index(page, `id="hostfacts-dpkg.dpkg"`) {
		t.Errorf("page does not show the records in the order the inventory sent them:\n%s", page)
	}
}

func TestRecordThatArrivedAfterItsTimesWereReadShowsNoTimeNotAWrongOne(t *testing.T) {
	h := mustHandler(t, hostOf(receivedOf("hostfacts", "dmi", "2026-12-01T00:00:05Z"),
		recordOf("hostfacts", "dmi", `{}`), recordOf("hostfacts", "os", `{}`)))

	page := get(t, h, "/hosts/"+hostA)

	if row := page[strings.Index(page, `<a href="#hostfacts.os">`):]; !strings.Contains(row[:strings.Index(row, "</tr>")], "<td></td>") {
		t.Errorf("row of the record without a time of receiving shows one:\n%s", page)
	}
}

func TestHostTheInventoryHasNotIsNotFound(t *testing.T) {
	h := mustHandler(t, map[string]string{})

	if resp := answer(h, "/hosts/"+hostA); resp.Code != http.StatusNotFound {
		t.Errorf("page of a host the inventory has not = %d, want 404", resp.Code)
	}
}

func TestTableOfObjectsThatShareNoKeyShowsOnlySoManyColumns(t *testing.T) {
	var objects []string
	for i := range maxColumns + 10 {
		objects = append(objects, fmt.Sprintf(`{"k%02d":"v"}`, i))
	}
	h := mustHandler(t, hostOf(receivedOf("p", "wide", "2026-12-01T00:00:05Z"),
		recordOf("p", "wide", `{"list":[`+strings.Join(objects, ",")+`]}`)))

	page := get(t, h, "/hosts/"+hostA)

	mustHave(t, page, "<th>k49</th>", "Only the first 50 of 60 columns are shown.")
	if strings.Contains(page, "<th>k50</th>") || strings.Count(page, "<td>v</td>") != 50 {
		t.Errorf("page shows more than %d columns of a table of 60", maxColumns)
	}
}
