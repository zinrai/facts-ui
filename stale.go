package main

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// A record generated longer ago than staleAfter is stale, and coloured
// again past staleMonth. A week, not a day: a day is how often hosts send,
// so a late run, a reboot or maintenance would list hosts that are back
// by themselves, among those that are gone or broken and stay. Constants,
// not flags or a choice on the page: the page then shows the same to
// everyone who is given its URL.
const (
	staleAfter = 7 * 24 * time.Hour
	staleMonth = 30 * 24 * time.Hour
	classWeek  = "old-week"
	classMonth = "old-month"
)

// stalePage is the hosts with a stale record. Those that send no more are
// apart from those that still send: for the first the host or what sends
// its records is to be looked at, for the others one producer. Each is
// asked for by itself, one host more than a page lists to know of more:
// hosts with a producer that fails for long must not push the hosts
// that are gone off the page. No count of all the stale hosts, nor of
// all the hosts to set them against: the inventory would have to send
// every host for it, and most of all when every host is stale.
type stalePage struct {
	Silent []hostSummary
	Old    []hostSummary
}

func (inv inventory) stalePage(ctx context.Context, since time.Time) (stalePage, error) {
	silent, err := inv.hostsSilent(ctx, since, maxHosts+1)
	if err != nil {
		return stalePage{}, err
	}
	old, err := inv.hostsBehind(ctx, since, maxHosts+1)
	return stalePage{Silent: silent, Old: old}, err
}

// listed is the hosts a page lists of those it was sent, with a note
// when it was sent more. So many are not each a matter of its own: what
// they share is to be looked at, which a longer list would not show.
func listed(hosts []hostSummary, note string) ([]hostSummary, []string) {
	if len(hosts) <= maxHosts {
		return hosts, nil
	}
	return hosts[:maxHosts], []string{note}
}

// ageClasses is the class that colours a time by how long ago it is, or
// none for a time that is not long ago.
func ageClasses(t time.Time) []string {
	d := time.Since(t)
	switch {
	case d >= staleMonth:
		return []string{classMonth}
	case d >= staleAfter:
		return []string{classWeek}
	default:
		return nil
	}
}

// staleView is the stale page as its template fills it in. Each list of
// hosts is there only when it has hosts, and the legend when either has.
type staleView struct {
	frame
	Summary string
	Notes   []string
	Legend  shown
	Silent  []silentView
	Old     []oldView
}

type silentView struct {
	Count string
	Notes []string
	Hosts []silentHost
}

type hostLink struct {
	URL  string
	Host string
}

type silentHost struct {
	hostLink
	MachineID string
	Records   int
	Received  timeView
}

type oldView struct {
	Count string
	Notes []string
	Hosts []oldHost
}

type oldHost struct {
	hostLink
	MachineID string
	Kind      string
	Producer  string
	Generated timeView
	Received  timeView
}

func (p stalePage) view() staleView {
	v := staleView{frame: newFrame("Stale records", staleURL), Summary: "No host has a record generated over a week ago."}
	if len(p.Silent)+len(p.Old) == 0 {
		return v
	}
	v.Summary = "Hosts with a record generated over a week ago."
	v.Legend = once
	if silent, notes := listed(p.Silent, "Only the 500 hosts that sent longest ago are shown."); len(silent) > 0 {
		v.Silent = []silentView{{Count: counted(len(silent), "row"), Notes: notes, Hosts: silentHosts(silent)}}
	}
	if old, notes := listed(p.Old, "Only the 500 hosts with the oldest records are shown."); len(old) > 0 {
		v.Old = []oldView{{Count: counted(len(old), "row"), Notes: notes, Hosts: oldHosts(old)}}
	}
	return v
}

func silentHosts(hosts []hostSummary) []silentHost {
	var views []silentHost
	for _, h := range hosts {
		views = append(views, silentHost{hostLink: hostLink{URL: hostURL(h.MachineID), Host: h.Host},
			MachineID: h.MachineID, Records: h.Records, Received: viewTime(h.LastReceivedAt)})
	}
	return views
}

func oldHosts(hosts []hostSummary) []oldHost {
	var views []oldHost
	for _, h := range hosts {
		o := h.OldestRecord
		views = append(views, oldHost{hostLink: hostLink{URL: hostURL(h.MachineID), Host: h.Host},
			MachineID: h.MachineID, Kind: o.Kind, Producer: o.Producer,
			Generated: viewTime(o.GeneratedAt), Received: viewTime(o.ReceivedAt)})
	}
	return views
}

func stalePageHandler(w http.ResponseWriter, r *http.Request, inv inventory) {
	p, err := inv.stalePage(r.Context(), time.Now().Add(-staleAfter))
	if errors.Is(err, errBusy) {
		// The page, as the search answers when the inventory is busy: it
		// is reached from every page, and tells what to do.
		render(w, "stale.html", staleView{frame: newFrame("Stale records", staleURL), Summary: "Not listed.", Notes: []string{busyNote}})
		return
	}
	if err != nil {
		inventoryError(w, "listing hosts", err)
		return
	}
	render(w, "stale.html", p.view())
}
