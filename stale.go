package main

import (
	"errors"
	"net/http"
	"slices"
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
// its records is to be looked at, for the others one producer. No count
// of the stale hosts, nor of all the hosts to set them against: the
// inventory would have to send every host for it, and most of all when
// every host is stale. More tells that there are more than are listed.
type stalePage struct {
	Silent []hostSummary
	Old    []hostSummary
	More   bool
}

// newStalePage sets apart, of the hosts with a record generated before a
// time, those that sent nothing since from those that still send. The
// inventory picked the hosts and put the oldest record first; one more
// than a page lists was asked for, to know of more.
func newStalePage(hosts []hostSummary, before time.Time) stalePage {
	var p stalePage
	if len(hosts) > maxHosts {
		p.More, hosts = true, hosts[:maxHosts]
	}
	for _, h := range hosts {
		if h.LastReceivedAt.Before(before) {
			p.Silent = append(p.Silent, h)
			continue
		}
		p.Old = append(p.Old, h)
	}
	// By when they last sent, not by their oldest record: a host that
	// stopped last week with a producer broken for a year stopped last week.
	slices.SortStableFunc(p.Silent, func(a, b hostSummary) int {
		return a.LastReceivedAt.Compare(b.LastReceivedAt)
	})
	return p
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
	Hosts []silentHost
}

// hostLink is a host by its name, leading to its page.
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
	v.Summary = "Hosts with a record generated over a week ago, the oldest first."
	v.Legend = once
	if p.More {
		// So many are not each a matter of its own: what they share is
		// to be looked at, which a longer list would not show.
		v.Notes = []string{"Only the 500 hosts with the oldest records are shown."}
	}
	if len(p.Silent) > 0 {
		v.Silent = []silentView{{Count: counted(len(p.Silent), "row"), Hosts: silentHosts(p.Silent)}}
	}
	if len(p.Old) > 0 {
		v.Old = []oldView{{Count: counted(len(p.Old), "row"), Hosts: oldHosts(p.Old)}}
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
	before := time.Now().Add(-staleAfter)
	hosts, err := inv.hostsBehind(r.Context(), before, maxHosts+1)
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
	render(w, "stale.html", newStalePage(hosts, before).view())
}
