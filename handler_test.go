package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	hostA = "0123456789abcdef0123456789abcdef"
	hostB = "fedcba9876543210fedcba9876543210"
)

// mustHandler serves the pages over a fake inventory that answers each
// path and query with the body given for it: 400 for a body that starts
// with "refused: ", 503 for "busy", 500 for "failed", and 404 for what
// it was given no body for.
func mustHandler(t *testing.T, answers map[string]string) http.Handler {
	t.Helper()
	byRequest := map[string]string{}
	for path, body := range answers {
		u, err := url.Parse(path)
		if err != nil {
			t.Fatal(err)
		}
		byRequest[u.Path+"?"+u.Query().Encode()] = body
	}
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := byRequest[r.URL.Path+"?"+timeless(r.URL.Query()).Encode()]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if said, refused := strings.CutPrefix(body, "refused: "); refused {
			http.Error(w, said, http.StatusBadRequest)
			return
		}
		if body == "busy" {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		if body == "failed" {
			http.Error(w, "failed", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(fake.Close)
	return newHandler(inventory{base: fake.URL, client: fake.Client()})
}

// timeless is a query with how long ago, in whole hours, for a time of the
// moment it was asked at, which no test can name.
func timeless(q url.Values) url.Values {
	for _, name := range []string{"oldest_before", "received_before", "received_since"} {
		at, err := time.Parse(time.RFC3339, q.Get(name))
		if err == nil {
			q.Set(name, time.Since(at).Truncate(time.Hour).String())
		}
	}
	return q
}

func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))
	if resp.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %q, want 200", path, resp.Code, resp.Body.String())
	}
	return resp.Body.String()
}

// answer is what a page answers, when it may be other than 200.
func answer(h http.Handler, path string) *httptest.ResponseRecorder {
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))
	return resp
}

// mustHave fails for every part the page is without.
func mustHave(t *testing.T, page string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(page, part) {
			t.Errorf("page is without %s:\n%s", part, page)
		}
	}
}

func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
