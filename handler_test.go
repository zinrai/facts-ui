package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const hostA = "0123456789abcdef0123456789abcdef"

// mustHandler serves the pages over a fake inventory that answers each
// path and query with the body given for it.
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
		body, ok := byRequest[r.URL.Path+"?"+r.URL.Query().Encode()]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if said, refused := strings.CutPrefix(body, "refused: "); refused {
			http.Error(w, said, http.StatusBadRequest)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(fake.Close)
	return newHandler(inventory{base: fake.URL, client: fake.Client()})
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

func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
