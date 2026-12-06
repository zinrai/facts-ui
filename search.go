package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// asked is what was typed into the search: a value, and how the values of
// the hosts are to match it.
type asked struct {
	Q     string
	Match string
}

// matches are the matches the inventory takes, each as the pages word it
// in a sentence, as in "a value starting with ssl", and on the form.
var matches = []struct{ match, phrase, option string }{
	{"is", "equal to", "is"},
	{"prefix", "starting with", "starts with"},
}

// matchPhrase is "" for a match the inventory does not take.
func matchPhrase(match string) string {
	for _, m := range matches {
		if m.match == match {
			return m.phrase
		}
	}
	return ""
}

func (a asked) url() string {
	return "/?" + url.Values{"q": {a.Q}, "match": {a.Match}}.Encode()
}

// marked tells whether a value is what was searched for, so that the page
// can show why a row matched.
func (a asked) marked(n node) bool {
	if n.kind == arrayNode {
		return a.anyMarked(n.items)
	}
	if !n.isText {
		return false
	}
	switch a.Match {
	case "prefix":
		return strings.HasPrefix(n.scalar, a.Q)
	default:
		return n.scalar == a.Q
	}
}

func (a asked) anyMarked(items []node) bool {
	for _, item := range items {
		if a.marked(item) {
			return true
		}
	}
	return false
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

// groupRows splits rows, which come ordered by producer and kind, into one
// group per producer and kind.
func (a asked) groupRows(rows []searchRow) []searchGroup {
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
		groups[i].Columns = a.columns(groups[i].Rows)
	}
	return groups
}

// columns returns the keys of the rows' objects, the columns that hold
// the value searched for first: on a narrow screen the rest of a wide
// table is out of sight, and the row would not show why it matched.
func (a asked) columns(rows []searchRow) []string {
	var objects []node
	for _, r := range rows {
		objects = append(objects, r.Object)
	}
	var hit, rest []string
	for _, c := range columnsOf(objects) {
		if a.columnHit(c, rows) {
			hit = append(hit, c)
			continue
		}
		rest = append(rest, c)
	}
	return slices.Concat(hit, rest)
}

// maxColumns is how many columns a table shows. The keys of its objects
// are not the pages' to bound, and a table of objects that share no key
// has as many columns as rows: a few kilobytes of such a record would be
// tens of megabytes of page.
const maxColumns = 50

// firstColumns is the columns a table shows, with a note when it is not
// all of them.
func firstColumns(columns []string) ([]string, []string) {
	if len(columns) <= maxColumns {
		return columns, nil
	}
	return columns[:maxColumns], []string{fmt.Sprintf("Only the first %d of %d columns are shown.", maxColumns, len(columns))}
}

func (a asked) columnHit(column string, rows []searchRow) bool {
	for _, r := range rows {
		if a.marked(r.Object.get(column)) {
			return true
		}
	}
	return false
}

// searchView is the search page as its template fills it in.
type searchView struct {
	frame
	Q       string
	Focus   shown
	Matches []matchOption
	Notes   []string
	Nothing []nothingView
	Groups  []groupView
	Hints   shown
}

type matchOption struct {
	Match    string
	Text     string
	Selected shown
}

// nothingView tells that no host was found. Wider is the search for what
// starts with the value, when that was not the one made.
type nothingView struct {
	How   string
	Q     string
	Wider []string
}

// groupView is one place the value was found in: a kind of a producer, or
// the names of the hosts. Whichever, it is a heading and a table whose
// rows count hosts, so that one result is read as any other. From is the
// producer, of a kind.
type groupView struct {
	Name    string
	From    []string
	Count   string
	Notes   []string
	Columns []string
	Rows    []rowView
}

// rowView is a row with how many hosts have it. The count leads to them,
// by the same link on every row: what it leads to depends on how many
// they are, which the count shows, and on nothing else.
type rowView struct {
	Hosts int
	URL   string
	Cells []cellView
}

// cellView is a cell with the class that sets it apart, if any.
type cellView struct {
	Classes []string
	Value   valueView
}

// classHit is the class of a cell that holds the value searched for.
const classHit = "hit"

// newSearchView is the page before anything was searched for, or when the
// search was not made, with the form filled in as it was sent.
func newSearchView(a asked) searchView {
	v := searchView{frame: newFrame("Search", searchURL), Q: a.Q}
	for _, m := range matches {
		v.Matches = append(v.Matches, matchOption{Match: m.match, Text: m.option, Selected: shownIf(m.match == a.Match)})
	}
	return v
}

// found fills in what the inventory found.
func (v searchView) found(a asked, res searchResult, named []hostSummary) searchView {
	v.Title = a.Q
	// One host more than a page shows was asked for, to know of more.
	more := len(named) > maxHosts
	if more {
		named = named[:maxHosts]
	}
	if res.Truncated || more {
		v.Notes = append(v.Notes, "Only the first 500 rows are shown. Narrow the search.")
	}
	if len(res.Rows) == 0 && len(named) == 0 {
		v.Nothing = []nothingView{a.nothing()}
	}
	if len(named) > 0 {
		v.Groups = append(v.Groups, viewNames(named))
	}
	for _, g := range a.groupRows(res.Rows) {
		v.Groups = append(v.Groups, a.viewGroup(g))
	}
	return v
}

func (a asked) nothing() nothingView {
	n := nothingView{How: matchPhrase(a.Match), Q: a.Q}
	if a.Match != "prefix" {
		n.Wider = []string{asked{Q: a.Q, Match: "prefix"}.url()}
	}
	return n
}

// maxHosts is how many hosts a page lists, those found by their name and
// those with a stale record: as many as the rows the inventory gives a
// search. A page of every host there is is one nobody reads.
const maxHosts = 500

// viewNames is the hosts found by their name, a row each, which leads to
// the host as every row of one host does. Not a row for each name with
// how many hosts have it: the hosts of a name would have to be counted
// here, from the hosts a page was sent, which are not all of them. Two
// hosts of one name, as a reinstalled host leaves, are two rows told
// apart by their machine_id.
func viewNames(named []hostSummary) groupView {
	v := groupView{Name: "host names", Count: counted(len(named), "row"), Columns: []string{"host", "machine_id"}}
	for _, h := range named {
		name := cellView{Classes: []string{classHit}, Value: valueView{Texts: []string{h.Host}}}
		id := cellView{Value: valueView{Texts: []string{h.MachineID}}}
		v.Rows = append(v.Rows, rowView{Hosts: 1, URL: hostURL(h.MachineID), Cells: []cellView{name, id}})
	}
	return v
}

func (a asked) viewGroup(g searchGroup) groupView {
	v := groupView{Name: g.Kind, From: []string{g.Producer}, Count: counted(len(g.Rows), "row")}
	v.Columns, v.Notes = firstColumns(g.Columns)
	for _, r := range g.Rows {
		v.Rows = append(v.Rows, rowView{Hosts: r.Hosts, URL: foundURL(r.Found), Cells: a.viewCells(r, v.Columns)})
	}
	return v
}

func (a asked) viewCells(r searchRow, columns []string) []cellView {
	var cells []cellView
	for _, c := range columns {
		cells = append(cells, a.viewCell(r, c))
	}
	return cells
}

func (a asked) viewCell(r searchRow, column string) cellView {
	value := r.Object.get(column)
	if a.marked(value) {
		return cellView{Classes: []string{classHit}, Value: viewValue(value)}
	}
	return cellView{Value: viewValue(value)}
}

// searchAll searches the values of the hosts and their names.
func (inv inventory) searchAll(ctx context.Context, a asked) (searchResult, []hostSummary, error) {
	res, err := inv.search(ctx, a.Q, a.Match)
	if err != nil {
		return res, nil, err
	}
	named, err := inv.hostsNamed(ctx, a.Q, a.Match, maxHosts+1)
	return res, named, err
}

func searchPageHandler(w http.ResponseWriter, r *http.Request, inv inventory) {
	a := asked{Q: strings.TrimSpace(r.URL.Query().Get("q")), Match: r.URL.Query().Get("match")}
	if a.Match == "" {
		a.Match = "is"
	}
	if matchPhrase(a.Match) == "" {
		http.Error(w, "match is is or prefix", http.StatusBadRequest)
		return
	}
	v := newSearchView(a)
	if a.Q == "" {
		v.Focus, v.Hints = once, once
		render(w, "search.html", v)
		return
	}
	res, named, err := inv.searchAll(r.Context(), a)
	var refused refusedError
	if errors.As(err, &refused) {
		v.Focus, v.Hints = once, once
		v.Notes = []string{"Not searched: " + string(refused) + "."}
		render(w, "search.html", v)
		return
	}
	if errors.Is(err, errBusy) {
		// The page, not an error alone: what was typed stays typed, and
		// searching again is one press.
		v.Notes = []string{"Not searched. " + busyNote}
		render(w, "search.html", v)
		return
	}
	if err != nil {
		inventoryError(w, "searching", err)
		return
	}
	render(w, "search.html", v.found(a, res, named))
}
