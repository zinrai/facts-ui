package main

import (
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
	staleAfter  = 7 * 24 * time.Hour
	staleMonth  = 30 * 24 * time.Hour
	classWeek   = "old-week"
	classMonth  = "old-month"
	classRecent = ""
)

// stalePage is the hosts with a stale record. Those that send no more are
// apart from those that still send: for the first the host or what sends
// its records is to be looked at, for the others one producer. No count
// of all the hosts to set them against: the inventory would have to send
// every host for it.
type stalePage struct {
	Title  string
	Nav    string
	Silent []hostSummary
	Old    []hostSummary
}

func (p stalePage) Stale() int {
	return len(p.Silent) + len(p.Old)
}

// newStalePage sets apart, of the hosts with a record generated before a
// time, those that sent nothing since from those that still send. The
// inventory picked the hosts and put the oldest record first.
func newStalePage(hosts []hostSummary, before time.Time) stalePage {
	p := stalePage{Title: "Stale records", Nav: "stale"}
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

// ageClass is the class that colours a time by how long ago it is.
func ageClass(t time.Time) string {
	d := time.Since(t)
	switch {
	case d >= staleMonth:
		return classMonth
	case d >= staleAfter:
		return classWeek
	default:
		return classRecent
	}
}

func stalePageHandler(w http.ResponseWriter, r *http.Request, inv inventory) {
	before := time.Now().Add(-staleAfter)
	hosts, err := inv.hostsBehind(r.Context(), before)
	if err != nil {
		inventoryError(w, "listing hosts", err)
		return
	}
	render(w, "stale.html", newStalePage(hosts, before))
}
