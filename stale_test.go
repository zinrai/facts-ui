package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// The inventory's lists of the stale hosts, as the page asks for them:
// those that sent nothing for a week, and those that sent since and have
// a record generated over a week ago.
const (
	silentHosts501 = "/api/hosts?limit=501&received_before=168h0m0s"
	oldHosts501    = "/api/hosts?limit=501&oldest_before=168h0m0s&received_since=168h0m0s"
)

// hostsJSON is n hosts named PREFIX-0000 and so on, as the inventory lists
// them.
func hostsJSON(prefix string, n int, received, oldest time.Time) string {
	var hosts []string
	for i := range n {
		hosts = append(hosts, hostJSON(fmt.Sprintf("%s-%04d", prefix, i), received, oldest))
	}
	return "[" + strings.Join(hosts, ",") + "]"
}

func TestStalePageListsTheHostsThatSendNoMoreApartFromThoseWithAnOldRecord(t *testing.T) {
	h := mustHandler(t, map[string]string{
		silentHosts501: hostsJSON("gone", 1, hoursAgo(240), hoursAgo(240)),
		oldHosts501:    hostsJSON("sends", 1, hoursAgo(1), hoursAgo(240)),
	})

	page := get(t, h, "/stale")

	silent, old := strings.Index(page, "Hosts that send no more"), strings.Index(page, "Old records of hosts that still send")
	if silent < 0 || old < silent || strings.Index(page, "gone-0000") > old || strings.Index(page, "sends-0000") < old {
		t.Fatalf("page does not list gone-0000 as sending no more and sends-0000 after it, as still sending:\n%s", page)
	}
	mustHave(t, page[old:], `<td>dpkg</td><td>hostfacts-dpkg</td><td class="old-week">`)
	if strings.Count(page, "&middot; 1 row</span>") != 2 || strings.Contains(page, "Only the 500") {
		t.Errorf("page does not show each list as 1 row and all there is:\n%s", page)
	}
}

func TestHostsWithAnOldRecordBeyondThoseAPageListsLeaveTheSilentOnesListed(t *testing.T) {
	h := mustHandler(t, map[string]string{
		silentHosts501: hostsJSON("gone", maxHosts, hoursAgo(240), hoursAgo(240)),
		oldHosts501:    hostsJSON("sends", maxHosts+1, hoursAgo(1), hoursAgo(240)),
	})

	page := get(t, h, "/stale")

	mustHave(t, page, "gone-0499", "sends-0499", "Only the 500 hosts with the oldest records are shown.")
	if strings.Contains(page, "sends-0500") || strings.Contains(page, "sent longest ago are shown") {
		t.Errorf("page lists the 501st host with an old record, or says that silent hosts are left out when all 500 are listed")
	}
}

func TestSilentHostsBeyondThoseAPageListsAreLeftOutAndThePageSaysSo(t *testing.T) {
	h := mustHandler(t, map[string]string{
		silentHosts501: hostsJSON("gone", maxHosts+1, hoursAgo(240), hoursAgo(240)),
		oldHosts501:    `[]`,
	})

	page := get(t, h, "/stale")

	mustHave(t, page, "gone-0499", "Only the 500 hosts that sent longest ago are shown.")
	if strings.Contains(page, "gone-0500") {
		t.Errorf("page lists the 501st silent host")
	}
}

func TestStalePageTellsThatTheInventoryIsBusyWithEitherList(t *testing.T) {
	for _, busy := range []string{silentHosts501, oldHosts501} {
		answers := map[string]string{silentHosts501: `[]`, oldHosts501: `[]`}
		answers[busy] = "busy"

		mustHave(t, get(t, mustHandler(t, answers), "/stale"), "Try again shortly", `<a href="/"`)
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
	return hostSummary{MachineID: hostA, Host: host, LastReceivedAt: received, Records: 2,
		OldestRecord: recordTime{Producer: "hostfacts-dpkg", Kind: "dpkg", GeneratedAt: oldest, ReceivedAt: received}}
}

func hostJSON(host string, received, oldest time.Time) string {
	b, err := json.Marshal(summary(host, received, oldest))
	if err != nil {
		panic(err)
	}
	return string(b)
}
