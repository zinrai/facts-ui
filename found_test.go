package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestHostNamesAsTextAreOneALine(t *testing.T) {
	h := mustHandler(t, map[string]string{
		foundOpenssl: `{"per_host":[],"hosts":[{"machine_id":"` + hostA + `","host":"web-tokyo-001"},{"machine_id":"` + hostA + `","host":"web-tokyo-002"}]}`,
	})

	names := get(t, h, "/found?format=txt&row="+url.QueryEscape(foundOpenssl))

	if names != "web-tokyo-001\nweb-tokyo-002\n" {
		t.Errorf("names = %q, want the two hosts, one a line", names)
	}
}

func TestOnlyTheFoundOfARowIsFollowed(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/hosts": `[]`})

	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/found?format=txt&row="+url.QueryEscape("/api/hosts"), nil))

	if resp.Code != http.StatusBadRequest {
		t.Errorf("following /api/hosts as a row = %d, want 400", resp.Code)
	}
}

func TestCSVHasEachHostWithItsOwnValues(t *testing.T) {
	const foundR650 = `/api/found?object={"product":"R650"}&per_host=serial&q=R650`
	h := mustHandler(t, map[string]string{
		"/api/search?q=R650&match=is": `{"rows":[{"producer":"hostfacts","kind":"dmi",
			"object":{"product":"R650"},"per_host":["serial"],"hosts":1,"found":` + quote(foundR650) + `}],"truncated":false}`,
		"/api/hosts?host=R650&match=is": `[]`,
		foundR650:                       `{"per_host":["serial"],"hosts":[{"machine_id":"` + hostA + `","host":"web-tokyo-001","own":{"serial":"CCC1128"}}]}`,
	})

	page := get(t, h, "/?q=R650")
	rows := get(t, h, "/found?format=csv&row="+url.QueryEscape(foundR650))

	if link := `href="/found?format=csv&row=` + url.QueryEscape(foundR650) + `"`; !strings.Contains(page, strings.ReplaceAll(link, "&", "&amp;")) {
		t.Errorf("page does not link the row to its CSV with %s:\n%s", link, page)
	}
	if want := "host,machine_id,serial\nweb-tokyo-001," + hostA + ",CCC1128\n"; rows != want {
		t.Errorf("CSV = %q, want %q", rows, want)
	}
}
