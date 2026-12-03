package main

import (
	"errors"
	"net/http"
	"slices"
	"strings"
)

type searchPage struct {
	Title     string
	Nav       string
	Q         string
	Match     string
	Searched  bool
	Hosts     []hostSummary
	Groups    []searchGroup
	Truncated bool
	Refused   string
}

// searchGroup is the rows of one producer and kind, shown as one table
// whose columns are the keys of all its objects: a kind may hold objects of
// several shapes, as hostfacts' net holds interfaces and addresses.
type searchGroup struct {
	Producer string
	Kind     string
	Columns  []string
	Rows     []searchRow
}

// Marked tells whether a cell holds the value searched for, so that the
// page can show why a row matched.
func (p searchPage) Marked(n node) bool {
	if n.IsArray() {
		return p.anyMarked(n.items)
	}
	if !n.isText {
		return false
	}
	switch p.Match {
	case "prefix":
		return strings.HasPrefix(n.scalar, p.Q)
	case "contains":
		return strings.Contains(n.scalar, p.Q)
	default:
		return n.scalar == p.Q
	}
}

// matchPhrases are the matches the inventory takes, each as the pages
// word it.
var matchPhrases = map[string]string{"is": "equal to", "prefix": "starting with", "contains": "containing"}

// How words the match of the search, as in "a value containing ssl".
func (p searchPage) How() string {
	return matchPhrases[p.Match]
}

func (p searchPage) anyMarked(items []node) bool {
	for _, item := range items {
		if p.Marked(item) {
			return true
		}
	}
	return false
}

func (r searchRow) IsPerHost(column string) bool {
	return slices.Contains(r.PerHost, column)
}

// FoundURL is the page of the row's hosts. The row's URL in the inventory
// is carried whole, not taken apart: what names a row is the inventory's
// to change.
func (r searchRow) FoundURL() string {
	return foundPageURL(r.Found, "")
}

func searchPageHandler(w http.ResponseWriter, r *http.Request, inv inventory) {
	p := searchPage{
		Title: "Search",
		Nav:   "search",
		Q:     strings.TrimSpace(r.URL.Query().Get("q")),
		Match: r.URL.Query().Get("match"),
	}
	if p.Match == "" {
		p.Match = "is"
	}
	if p.How() == "" {
		http.Error(w, "match is is, prefix or contains", http.StatusBadRequest)
		return
	}
	if p.Q == "" {
		render(w, "search.html", p)
		return
	}
	res, err := inv.search(r.Context(), p.Q, p.Match)
	var refused refusedError
	if errors.As(err, &refused) {
		p.Refused = string(refused)
		render(w, "search.html", p)
		return
	}
	if err != nil {
		inventoryError(w, "searching", err)
		return
	}
	p.Hosts, err = inv.hostsNamed(r.Context(), p.Q, p.Match)
	if err != nil {
		inventoryError(w, "searching hosts", err)
		return
	}
	p.Searched = true
	p.Title = p.Q
	p.Truncated = res.Truncated
	p.Groups = p.groupRows(res.Rows)
	render(w, "search.html", p)
}

// groupRows splits rows, which come ordered by producer and kind, into one
// group per producer and kind.
func (p searchPage) groupRows(rows []searchRow) []searchGroup {
	var groups []searchGroup
	for _, r := range rows {
		last := len(groups) - 1
		if last < 0 || groups[last].Producer != r.Producer || groups[last].Kind != r.Kind {
			groups = append(groups, searchGroup{Producer: r.Producer, Kind: r.Kind})
			last++
		}
		groups[last].Rows = append(groups[last].Rows, r)
	}
	for i := range groups {
		groups[i].Columns = p.columns(groups[i].Rows)
	}
	return groups
}

// columns returns the keys of the rows' objects with the per-host ones
// last, and the columns that hold the value searched for first: on a
// narrow screen the rest of a wide table is out of sight, and the row would
// not show why it matched.
func (p searchPage) columns(rows []searchRow) []string {
	var objects []node
	var perHost []string
	for _, r := range rows {
		objects = append(objects, r.Object)
		perHost = appendMissing(perHost, r.PerHost)
	}
	var hit, rest []string
	for _, c := range columnsOf(objects) {
		if p.columnHit(c, rows) {
			hit = append(hit, c)
			continue
		}
		rest = append(rest, c)
	}
	return slices.Concat(hit, rest, perHost)
}

func (p searchPage) columnHit(column string, rows []searchRow) bool {
	for _, r := range rows {
		if p.Marked(r.Object.Get(column)) {
			return true
		}
	}
	return false
}
