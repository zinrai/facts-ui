package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// foundOpenssl is the URL the fake inventory gives the one row of its
// search, with characters a query string must escape.
const foundOpenssl = `/api/found?object={"name":"openssl"}&q=openssl`

func TestSearchPageMarksTheValueFoundAndLinksTheRowToTheNamesOfItsHosts(t *testing.T) {
	h := mustHandler(t, map[string]string{
		"/api/search?q=openssl&match=is": `{"rows":[{"producer":"hostfacts-dpkg","kind":"dpkg",
			"object":{"version":"3.0.1","name":"openssl"},"per_host":[],"hosts":2,"found":` + quote(foundOpenssl) + `}],"truncated":false}`,
		"/api/hosts?host=openssl&match=is": `[]`,
	})

	page := get(t, h, "/?q=openssl")

	if !strings.Contains(page, `<td class="hit">openssl</td>`) || strings.Contains(page, `<td class="hit">3.0.1</td>`) {
		t.Errorf("page marks other than the cell that holds openssl:\n%s", page)
	}
	if link := `href="/found?format=txt&row=` + url.QueryEscape(foundOpenssl) + `"`; !strings.Contains(page, strings.ReplaceAll(link, "&", "&amp;")) {
		t.Errorf("page does not link the row to the names of its hosts with %s:\n%s", link, page)
	}
	if strings.Contains(page, "format=csv") {
		t.Errorf("page offers a CSV of a row whose hosts have no values of their own:\n%s", page)
	}
}

func TestSearchPageMarksACellThatContainsTheValueWhenAskedForWhatContainsIt(t *testing.T) {
	h := mustHandler(t, map[string]string{
		"/api/search?q=ssl&match=contains": `{"rows":[{"producer":"hostfacts-dpkg","kind":"dpkg",
			"object":{"name":"openssl","version":"3.0.1"},"per_host":[],"hosts":2,"found":` + quote(foundOpenssl) + `}],"truncated":false}`,
		"/api/hosts?host=ssl&match=contains": `[]`,
	})

	page := get(t, h, "/?q=ssl&match=contains")

	if !strings.Contains(page, `<td class="hit">openssl</td>`) || !strings.Contains(page, `<option value="contains" selected>`) {
		t.Errorf("page does not mark openssl, or does not keep contains chosen:\n%s", page)
	}
}

func TestSearchPageTellsWhatTheInventorySaidWhenItRefusedTheSearch(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/search?q=ss&match=contains": "refused: q is shorter than 3 characters"})

	page := get(t, h, "/?q=ss&match=contains")

	if !strings.Contains(page, "q is shorter than 3 characters") || !strings.Contains(page, `value="ss"`) {
		t.Errorf("page does not tell why ss was not searched for, or does not keep it typed:\n%s", page)
	}
}

func TestAMatchTheInventoryDoesNotTakeIsRefused(t *testing.T) {
	h := mustHandler(t, map[string]string{})

	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/?q=ssl&match=suffix", nil))

	if resp.Code != http.StatusBadRequest {
		t.Errorf("GET /?q=ssl&match=suffix = %d, want 400", resp.Code)
	}
}
