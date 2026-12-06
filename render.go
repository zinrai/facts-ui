package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

//go:embed web
var web embed.FS

// pages only range over what they are given and fill it in. What to
// show, and how to word it, is decided before: a template cannot be
// tested, and a decision in it is one more place to look for a decision.
var pages = template.Must(template.ParseFS(web, "web/*.html"))

// frame is what is around every page: its title and the links to the
// pages, the one that is shown marked.
type frame struct {
	Title string
	Links []navLink
}

type navLink struct {
	URL     string
	Text    string
	Current shown
}

const (
	searchURL = "/"
	staleURL  = "/stale"
	noLink    = ""
)

// newFrame marks the link to current, one of the URLs above, as the page
// that is shown.
func newFrame(title, current string) frame {
	f := frame{Title: title, Links: []navLink{{URL: searchURL, Text: "Search"}, {URL: staleURL, Text: "Stale records"}}}
	for i := range f.Links {
		f.Links[i].Current = shownIf(f.Links[i].URL == current)
	}
	return f
}

// shown is a part of a page, or an attribute of a tag, that is there or
// not: a template ranges over it, once or not at all.
type shown []struct{}

var once = shown{{}}

func shownIf(is bool) shown {
	if is {
		return once
	}
	return nil
}

// timeView is a time as "3 hours ago", with the exact time to show on
// hover and, when it is long ago, the class that colours it.
type timeView struct {
	ISO     string
	Ago     string
	Classes []string
}

func viewTime(t time.Time) timeView {
	return timeView{ISO: t.UTC().Format(time.RFC3339), Ago: since(t), Classes: ageClasses(t)}
}

// busyNote tells a person that pressing again later is all there is to
// do.
const busyNote = "The inventory is busy with as many searches and lists of this kind as it serves at once. Try again shortly."

// gone tells a person that what a link led to is in the inventory no
// more, as a host that was deleted since the page was shown.
const gone = "no host has this any more; search again"

// inventoryError answers what the inventory answered, as it meant it: a
// request it refused is refused with what it said, what it has no more
// is not found, and when it is busy the request is to be made again.
// None of those is a failure, and none is logged as one. Only what is
// left is: 502, the page is fine and what it reads from is not.
func inventoryError(w http.ResponseWriter, doing string, err error) {
	var refused refusedError
	switch {
	case errors.As(err, &refused):
		http.Error(w, string(refused), http.StatusBadRequest)
	case errors.Is(err, errNotFound):
		http.Error(w, gone, http.StatusNotFound)
	case errors.Is(err, errBusy):
		w.Header().Set("Retry-After", "1")
		http.Error(w, busyNote, http.StatusServiceUnavailable)
	default:
		log.Printf("%s: %v", doing, err)
		http.Error(w, doing+" failed: the inventory could not be read", http.StatusBadGateway)
	}
}

func render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	// Rendered to a buffer first, not to w: a template error would
	// otherwise leave half a page sent with 200.
	if err := pages.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("rendering %s: %v", name, err)
		http.Error(w, "page could not be rendered", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func since(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return ago(int(d.Minutes()), "minute")
	case d < 48*time.Hour:
		return ago(int(d.Hours()), "hour")
	default:
		return ago(int(d.Hours()/24), "day")
	}
}

func ago(n int, unit string) string {
	return counted(n, unit) + " ago"
}

// counted is a number of things, as "1 row" or "3 rows".
func counted(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}
