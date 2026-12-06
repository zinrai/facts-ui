package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestStalePageAsksForTheHostsWithARecordGeneratedOverAWeekAgo(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/hosts?limit=501&oldest_before=168h0m0s": `[` + hostJSON("gone-001", hoursAgo(240), hoursAgo(240)) + `]`})

	page := get(t, h, "/stale")

	if !strings.Contains(page, "gone-001") || !strings.Contains(page, "&middot; 1 row</span>") || strings.Contains(page, "Only the 500") {
		t.Errorf("page does not show the host the inventory has as a week behind, as 1 row and all there is:\n%s", page)
	}
}

func TestStaleHostsBeyondThoseAPageListsAreLeftOutAndThePageSaysSo(t *testing.T) {
	var hosts []hostSummary
	for i := range maxHosts + 1 {
		hosts = append(hosts, summary(fmt.Sprintf("gone-%04d", i), hoursAgo(240), hoursAgo(240)))
	}

	more, all := newStalePage(hosts, hoursAgo(7*24)), newStalePage(hosts[:maxHosts], hoursAgo(7*24))

	if len(more.Silent) != maxHosts || more.Silent[maxHosts-1].Host != "gone-0499" || len(more.view().Notes) != 1 {
		t.Errorf("page of 501 stale hosts lists %d and notes %q, want the first 500 and that more are left out", len(more.Silent), more.view().Notes)
	}
	if len(all.Silent) != maxHosts || len(all.view().Notes) != 0 {
		t.Errorf("page of 500 stale hosts lists %d and notes %q, want them all and no note", len(all.Silent), all.view().Notes)
	}
}

func TestStalePageListsHostsThatStillSendApartWithTheirOldRecord(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/hosts?limit=501&oldest_before=168h0m0s": `[` +
		hostJSON("gone-001", hoursAgo(240), hoursAgo(240)) + `,` + hostJSON("sends-001", hoursAgo(1), hoursAgo(240)) + `]`})

	page := get(t, h, "/stale")

	silent, old := strings.Index(page, "Hosts that send no more"), strings.Index(page, "Old records of hosts that still send")
	if silent < 0 || old < silent || strings.Index(page, "gone-001") > old || strings.Index(page, "sends-001") < old {
		t.Fatalf("page does not list gone-001 as sending no more and sends-001 after it, as still sending:\n%s", page)
	}
	mustHave(t, page[old:], `<td>dpkg</td><td>hostfacts-dpkg</td><td class="old-week">`)
}

func TestStalePageTellsThatTheInventoryIsBusy(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/hosts?limit=501&oldest_before=168h0m0s": "busy"})

	mustHave(t, get(t, h, "/stale"), "Try again shortly", `<a href="/"`)
}

func TestAHostThatStillSendsIsListedWithItsOldRecordNotAsSilent(t *testing.T) {
	hosts := []hostSummary{summary("gone-001", hoursAgo(240), hoursAgo(240)), summary("sends-001", hoursAgo(1), hoursAgo(240))}

	p := newStalePage(hosts, hoursAgo(7*24))

	if len(p.Silent) != 1 || p.Silent[0].Host != "gone-001" || len(p.Old) != 1 || p.Old[0].Host != "sends-001" {
		t.Errorf("silent = %+v, old = %+v, want gone-001 silent and sends-001 with an old record", p.Silent, p.Old)
	}
}

func TestSilentHostsAreListedByWhenTheyLastSent(t *testing.T) {
	// The inventory's order: by the oldest record, which lost-001's is.
	hosts := []hostSummary{summary("lost-001", hoursAgo(200), hoursAgo(9000)), summary("gone-001", hoursAgo(720), hoursAgo(720))}

	p := newStalePage(hosts, hoursAgo(7*24))

	if len(p.Silent) != 2 || p.Silent[0].Host != "gone-001" {
		t.Errorf("silent = %+v, want gone-001, which sent last 30 days ago, before lost-001, 8 days ago", p.Silent)
	}
}

func TestATimeIsColouredByHowLongAgoItIs(t *testing.T) {
	for hours, want := range map[int][]string{1: nil, 6 * 24: nil, 8 * 24: {classWeek}, 31 * 24: {classMonth}} {
		if got := ageClasses(hoursAgo(hours)); !slices.Equal(got, want) {
			t.Errorf("a time %d hours ago is coloured %q, want %q", hours, got, want)
		}
	}
}

func hoursAgo(hours int) time.Time {
	return time.Now().Add(-time.Duration(hours) * time.Hour)
}

// summary is a host that last sent at received and whose oldest record was
// generated at oldest.
func summary(host string, received, oldest time.Time) hostSummary {
	return hostSummary{MachineID: hostA, Host: host, LastGeneratedAt: received, LastReceivedAt: received, Records: 2,
		OldestRecord: recordTime{Producer: "hostfacts-dpkg", Kind: "dpkg", GeneratedAt: oldest, ReceivedAt: received}}
}

func hostJSON(host string, received, oldest time.Time) string {
	b, err := json.Marshal(summary(host, received, oldest))
	if err != nil {
		panic(err)
	}
	return string(b)
}
