package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestHostNamesAsTextAreOneALine(t *testing.T) {
	h := mustHandler(t, map[string]string{
		foundOpenssl: `{"producer":"hostfacts-dpkg","kind":"dpkg","object":{"name":"openssl"},"per_host":[],"q":"openssl","match":"is",
			"hosts":[{"machine_id":"` + hostA + `","host":"web-tokyo-001","generated_at":"2026-12-01T00:00:00Z","received_at":"2026-12-01T00:00:05Z"},
			         {"machine_id":"` + hostA + `","host":"web-tokyo-002","generated_at":"2026-12-01T00:00:00Z","received_at":"2026-12-01T00:00:05Z"}]}`,
	})

	names := get(t, h, "/found?format=txt&row="+url.QueryEscape(foundOpenssl))

	if names != "web-tokyo-001\nweb-tokyo-002\n" {
		t.Errorf("names = %q, want the two hosts, one a line", names)
	}
}

func TestOnlyTheFoundOfARowIsFollowed(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/hosts": `[]`})

	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/found?row="+url.QueryEscape("/api/hosts"), nil))

	if resp.Code != http.StatusBadRequest {
		t.Errorf("following /api/hosts as a row = %d, want 400", resp.Code)
	}
}
