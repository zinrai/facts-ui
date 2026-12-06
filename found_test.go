package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// ask asks for where the count of the row of foundOpenssl leads, without
// following a redirect.
func ask(h http.Handler, row string) *httptest.ResponseRecorder {
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/found?row="+url.QueryEscape(row), nil))
	return resp
}

func TestRowOfOneHostLeadsToThePageOfThatHost(t *testing.T) {
	h := mustHandler(t, map[string]string{
		foundOpenssl: `{"hosts":[{"machine_id":"` + hostA + `","host":"web-tokyo-001"}]}`,
	})

	resp := ask(h, foundOpenssl)

	if resp.Code != http.StatusSeeOther || resp.Header().Get("Location") != "/hosts/"+hostA {
		t.Errorf("row of one host = %d to %q, want 303 to /hosts/%s", resp.Code, resp.Header().Get("Location"), hostA)
	}
}

func TestRowOfSeveralHostsIsACSVOfNameAndMachineIDWhateverTheRow(t *testing.T) {
	h := mustHandler(t, map[string]string{
		foundOpenssl: `{"hosts":[{"machine_id":"` + hostA + `","host":"web-tokyo-001"},{"machine_id":"` + hostB + `","host":"web-tokyo-001"}]}`,
	})

	resp := ask(h, foundOpenssl)

	if want := "host,machine_id\nweb-tokyo-001," + hostA + "\nweb-tokyo-001," + hostB + "\n"; resp.Code != http.StatusOK || resp.Body.String() != want {
		t.Errorf("row of two hosts = %d %q, want %q", resp.Code, resp.Body.String(), want)
	}
	if kind, as := resp.Header().Get("Content-Type"), resp.Header().Get("Content-Disposition"); !strings.HasPrefix(kind, "text/csv") || !strings.Contains(as, "attachment") {
		t.Errorf("row of two hosts is sent as %q, %q, want a CSV to save", kind, as)
	}
}

func TestRowNoHostHasAnyMoreIsNotFound(t *testing.T) {
	h := mustHandler(t, map[string]string{foundOpenssl: `{"hosts":[]}`})

	if resp := ask(h, foundOpenssl); resp.Code != http.StatusNotFound {
		t.Errorf("row without hosts = %d %q, want 404", resp.Code, resp.Body.String())
	}
}

func TestBusyInventoryIsToldAsBusyNotAsBroken(t *testing.T) {
	h := mustHandler(t, map[string]string{foundOpenssl: "busy"})

	if resp := ask(h, foundOpenssl); resp.Code != http.StatusServiceUnavailable || resp.Header().Get("Retry-After") == "" {
		t.Errorf("busy inventory = %d, Retry-After %q, want 503 and when to ask again", resp.Code, resp.Header().Get("Retry-After"))
	}
}

func TestOnlyTheFoundOfARowIsFollowed(t *testing.T) {
	one := `{"hosts":[{"machine_id":"` + hostA + `","host":"web-tokyo-001"}]}`
	h := mustHandler(t, map[string]string{"/api/hosts": one, "/api/hosts?x=/api/found?": one})

	for _, row := range []string{"/api/hosts", "/api/hosts?x=/api/found?"} {
		if resp := ask(h, row); resp.Code != http.StatusBadRequest {
			t.Errorf("following %s as a row = %d, want 400", row, resp.Code)
		}
	}
}

func TestCountOfAHostNameLeadsAsTheCountOfARowDoes(t *testing.T) {
	h := mustHandler(t, map[string]string{
		"/api/hosts?host=web-tokyo-001&match=is": `[` + hostJSON("web-tokyo-001", hoursAgo(1), hoursAgo(1)) + `]`,
		"/api/hosts?host=web-tokyo-002&match=is": `[` + hostJSON("web-tokyo-002", hoursAgo(1), hoursAgo(1)) + `,` + hostJSON("web-tokyo-002", hoursAgo(1), hoursAgo(1)) + `]`,
		"/api/hosts?host=web-tokyo-003&match=is": `[]`,
	})

	one := httptest.NewRecorder()
	h.ServeHTTP(one, httptest.NewRequest(http.MethodGet, "/named?host=web-tokyo-001", nil))
	if one.Code != http.StatusSeeOther || !strings.HasPrefix(one.Header().Get("Location"), "/hosts/") {
		t.Errorf("name of one host = %d to %q, want 303 to the page of the host", one.Code, one.Header().Get("Location"))
	}
	two := httptest.NewRecorder()
	h.ServeHTTP(two, httptest.NewRequest(http.MethodGet, "/named?host=web-tokyo-002", nil))
	if two.Code != http.StatusOK || strings.Count(two.Body.String(), "\n") != 3 || !strings.HasPrefix(two.Body.String(), "host,machine_id\n") {
		t.Errorf("name of two hosts = %d %q, want a CSV of host,machine_id and two hosts", two.Code, two.Body.String())
	}
	none := httptest.NewRecorder()
	h.ServeHTTP(none, httptest.NewRequest(http.MethodGet, "/named?host=web-tokyo-003", nil))
	if none.Code != http.StatusNotFound {
		t.Errorf("name of no host = %d, want 404", none.Code)
	}
}
