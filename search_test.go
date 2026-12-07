package main

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// foundOpenssl is the URL the fake inventory gives the one row of its
// search, with characters a query string must escape.
const foundOpenssl = `/api/found?object={"name":"openssl"}`

func TestSearchPageMarksTheValueFoundAndLeadsFromTheCountOfARowToItsHosts(t *testing.T) {
	h := mustHandler(t, map[string]string{
		"/api/search?q=openssl&match=is": `{"rows":[{"producer":"hostfacts-dpkg","kind":"dpkg",
			"object":{"version":"3.0.1","name":"openssl","source":"openssl-src"},"hosts":2,"found":` + quote(foundOpenssl) + `}],"truncated":false}`,
		"/api/hosts?host=openssl&limit=501&match=is": `[]`,
	})

	page := get(t, h, "/?q=openssl")

	if !strings.Contains(page, `<td class="hit">openssl</td>`) || strings.Count(page, `class="hit"`) != 1 {
		t.Errorf("page marks other than the cell that is openssl:\n%s", page)
	}
	if !strings.Contains(page, `<th>name</th><th>version</th><th>source</th>`) {
		t.Errorf("page does not show the column that matched first, which the object has second:\n%s", page)
	}
	if link := `<a href="/found?row=` + url.QueryEscape(foundOpenssl) + `">2</a>`; !strings.Contains(page, link) {
		t.Errorf("page does not lead from the count of the row to its hosts with %s:\n%s", link, page)
	}
}

func TestSearchPageTellsWhatTheInventorySaidWhenItRefusedTheSearch(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/search?q=ss&match=prefix": "refused: q is shorter than 3 characters"})

	page := get(t, h, "/?q=ss&match=prefix")

	if !strings.Contains(page, "q is shorter than 3 characters") || !strings.Contains(page, `value="ss"`) {
		t.Errorf("page does not tell why ss was not searched for, or does not keep it typed:\n%s", page)
	}
}

func TestSearchPageTellsThatTheInventoryIsBusyAndKeepsWhatWasTyped(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/search?q=ssl&match=prefix": "busy"})

	page := get(t, h, "/?q=ssl&match=prefix")

	if !strings.Contains(page, "Try again shortly") || !strings.Contains(page, `value="ssl"`) || !strings.Contains(page, `<option value="prefix" selected>`) {
		t.Errorf("page does not tell that the inventory is busy, or does not keep ssl and starts with:\n%s", page)
	}
}

func TestHostNamesAreATableOfRowsThatCountHostsAsEveryOtherResult(t *testing.T) {
	reinstalled := strings.Replace(hostJSON("web-tokyo-001", hoursAgo(1), hoursAgo(1)), hostA, hostB, 1)
	h := mustHandler(t, map[string]string{
		"/api/search?q=web-&match=prefix":             `{"rows":[],"truncated":false}`,
		"/api/hosts?host=web-&limit=501&match=prefix": `[` + hostJSON("web-tokyo-001", hoursAgo(1), hoursAgo(1)) + `,` + reinstalled + `]`,
	})

	page := get(t, h, "/?q=web-&match=prefix")

	mustHave(t, page,
		`<h2>host names <span class="muted">2 rows</span></h2>`,
		`<thead><tr><th class="num">Hosts</th><th>host</th><th>machine_id</th></tr></thead>`,
		`<tr><td class="num"><a href="/hosts/`+hostA+`">1</a></td><td class="hit">web-tokyo-001</td><td>`+hostA+`</td></tr>`,
		`<tr><td class="num"><a href="/hosts/`+hostB+`">1</a></td><td class="hit">web-tokyo-001</td><td>`+hostB+`</td></tr>`)
}

func TestSearchPageShowsATableForEachProducerAndKind(t *testing.T) {
	row := func(producer, kind, object string) string {
		return `{"producer":"` + producer + `","kind":"` + kind + `","object":` + object + `,"hosts":1,"found":` + quote(foundOpenssl) + `}`
	}
	h := mustHandler(t, map[string]string{
		"/api/search?q=x&match=is": `{"rows":[` + row("a", "one", `{"p":"x"}`) + `,` + row("a", "one", `{"p":"x","q":"y"}`) + `,` +
			row("a", "two", `{"r":"x"}`) + `,` + row("b", "two", `{"s":"x"}`) + `],"truncated":true}`,
		"/api/hosts?host=x&limit=501&match=is": `[]`,
	})

	page := get(t, h, "/?q=x")

	mustHave(t, page,
		`<h2>one <span class="muted">from a &middot; 2 rows</span></h2>`, `<th>p</th><th>q</th></tr>`,
		`<h2>two <span class="muted">from a &middot; 1 row</span></h2>`, `<th>r</th></tr>`,
		`<h2>two <span class="muted">from b &middot; 1 row</span></h2>`, `<th>s</th></tr>`,
		"Only the first 500 rows are shown.")
}

func TestSearchPageShowsOnlySoManyColumnsOfObjectsThatShareNoKey(t *testing.T) {
	var members []string
	for i := range maxColumns + 10 {
		members = append(members, fmt.Sprintf(`"k%02d":"x"`, i))
	}
	h := mustHandler(t, map[string]string{
		"/api/search?q=x&match=is": `{"rows":[{"producer":"p","kind":"wide","object":{` + strings.Join(members, ",") +
			`},"hosts":1,"found":` + quote(foundOpenssl) + `}],"truncated":false}`,
		"/api/hosts?host=x&limit=501&match=is": `[]`,
	})

	page := get(t, h, "/?q=x")

	mustHave(t, page, "<th>k49</th>", "Only the first 50 of 60 columns are shown.")
	if strings.Contains(page, "<th>k50</th>") {
		t.Errorf("page shows more than %d columns of an object of 60", maxColumns)
	}
}

func TestHostNamesBeyondTheRowsOfAPageAreLeftOutAndThePageSaysSo(t *testing.T) {
	var hosts []string
	for i := range maxHosts + 1 {
		hosts = append(hosts, hostJSON(fmt.Sprintf("web-%04d", i), hoursAgo(1), hoursAgo(1)))
	}
	h := mustHandler(t, map[string]string{
		"/api/search?q=web-&match=prefix":             `{"rows":[],"truncated":false}`,
		"/api/hosts?host=web-&limit=501&match=prefix": `[` + strings.Join(hosts, ",") + `]`,
	})

	page := get(t, h, "/?q=web-&match=prefix")

	if !strings.Contains(page, "web-0499") || strings.Contains(page, "web-0500") {
		t.Errorf("page does not end the host names with the 500th")
	}
	for _, want := range []string{`<span class="muted">500 rows</span>`, "Only the first 500 rows are shown."} {
		if !strings.Contains(page, want) {
			t.Errorf("page that left a host name out is without %q", want)
		}
	}
}

func TestPageOfAsManyHostNamesAsItShowsDoesNotSayThatSomeAreLeftOut(t *testing.T) {
	var hosts []string
	for i := range maxHosts {
		hosts = append(hosts, hostJSON(fmt.Sprintf("web-%04d", i), hoursAgo(1), hoursAgo(1)))
	}
	h := mustHandler(t, map[string]string{
		"/api/search?q=web-&match=prefix":             `{"rows":[],"truncated":false}`,
		"/api/hosts?host=web-&limit=501&match=prefix": `[` + strings.Join(hosts, ",") + `]`,
	})

	if page := get(t, h, "/?q=web-&match=prefix"); strings.Contains(page, "Only the first") {
		t.Errorf("page of 500 host names says that some are left out")
	}
}
