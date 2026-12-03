package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestStalePageLeavesOutAHostThatIsDaysNotAWeekLate(t *testing.T) {
	h := mustHandler(t, map[string]string{"/api/hosts?order=oldest": `[` +
		hostJSON("gone-001", hoursAgo(240), hoursAgo(240)) + `,` + hostJSON("late-001", hoursAgo(48), hoursAgo(48)) + `]`})

	page := get(t, h, "/stale")

	if !strings.Contains(page, "gone-001") || strings.Contains(page, "late-001") || !strings.Contains(page, "1 of 2 hosts") {
		t.Errorf("page does not show only the host that is stale, as 1 of 2:\n%s", page)
	}
}

func TestAHostThatStillSendsIsListedWithItsOldRecordNotAsSilent(t *testing.T) {
	hosts := []hostSummary{summary("gone-001", hoursAgo(240), hoursAgo(240)), summary("sends-001", hoursAgo(1), hoursAgo(240))}

	p := newStalePage(hosts, time.Now())

	if len(p.Silent) != 1 || p.Silent[0].Host != "gone-001" || len(p.Old) != 1 || p.Old[0].Host != "sends-001" {
		t.Errorf("silent = %+v, old = %+v, want gone-001 silent and sends-001 with an old record", p.Silent, p.Old)
	}
}

func TestSilentHostsAreListedByWhenTheyLastSent(t *testing.T) {
	// The inventory's order: by the oldest record, which lost-001's is.
	hosts := []hostSummary{summary("lost-001", hoursAgo(200), hoursAgo(9000)), summary("gone-001", hoursAgo(720), hoursAgo(720))}

	p := newStalePage(hosts, time.Now())

	if len(p.Silent) != 2 || p.Silent[0].Host != "gone-001" {
		t.Errorf("silent = %+v, want gone-001, which sent last 30 days ago, before lost-001, 8 days ago", p.Silent)
	}
}

func TestATimeIsColouredByHowLongAgoItIs(t *testing.T) {
	for hours, want := range map[int]string{1: classRecent, 6 * 24: classRecent, 8 * 24: classWeek, 31 * 24: classMonth} {
		if got := ageClass(hoursAgo(hours)); got != want {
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
