package daily

import (
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/events"
)

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func days(list ...string) []time.Time {
	out := make([]time.Time, len(list))
	for i, s := range list {
		out[i] = day(s)
	}
	return out
}

func always(time.Time) bool { return true }

// 2026-11-23 is a Monday.
func TestComputeStreak(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		played   []time.Time
		today    string
		has      HasChallenge
		current  int
		longest  int
		freeze   bool
		todayYes bool
	}{
		{name: "never played", today: "2026-11-25"},
		{name: "only today", played: days("2026-11-25"), today: "2026-11-25", current: 1, longest: 1, todayYes: true},
		{name: "in a row", played: days("2026-11-23", "2026-11-24", "2026-11-25"), today: "2026-11-25", current: 3, longest: 3, todayYes: true},
		{name: "today not played yet", played: days("2026-11-23", "2026-11-24"), today: "2026-11-25", current: 2, longest: 2},
		{name: "one miss bridged", played: days("2026-11-23", "2026-11-25", "2026-11-26"), today: "2026-11-26", current: 3, longest: 3, freeze: true, todayYes: true},
		{name: "yesterday missed is bridged", played: days("2026-11-23", "2026-11-24"), today: "2026-11-26", current: 2, longest: 2, freeze: true},
		{name: "two misses in a week break", played: days("2026-11-23", "2026-11-25", "2026-11-27"), today: "2026-11-27", current: 2, longest: 2, freeze: true, todayYes: true},
		{name: "two misses after the last play", played: days("2026-11-23"), today: "2026-11-26", current: 0, longest: 1},
		{name: "misses in two weeks", played: days("2026-11-27", "2026-11-28", "2026-11-30", "2026-12-02"), today: "2026-12-02", current: 4, longest: 4, freeze: true, todayYes: true},
		{name: "longest before a break", played: days("2026-11-16", "2026-11-17", "2026-11-18", "2026-11-19", "2026-11-25"), today: "2026-11-25", current: 1, longest: 4, freeze: true, todayYes: true},
		{
			name:    "days without a challenge are neutral",
			played:  days("2026-11-23", "2026-11-27"),
			today:   "2026-11-27",
			has:     func(d time.Time) bool { return d.Before(day("2026-11-24")) || d.After(day("2026-11-26")) },
			current: 2, longest: 2, todayYes: true,
		},
		{
			// 2026-12-28 to 2027-01-03 is ISO week 53 of 2026.
			name:    "iso week 53 and the new year",
			played:  days("2026-12-28", "2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02", "2027-01-03", "2027-01-05"),
			today:   "2027-01-05",
			current: 7, longest: 7, freeze: true, todayYes: true,
		},
		{
			name:    "second miss in week 53 breaks",
			played:  days("2026-12-28", "2026-12-30", "2027-01-01", "2027-01-04"),
			today:   "2027-01-04",
			current: 1, longest: 2, todayYes: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			has := tc.has
			if has == nil {
				has = always
			}
			got := ComputeStreak(tc.played, day(tc.today), has)
			if got.Current != tc.current || got.Longest != tc.longest || got.FreezeUsedThisWeek != tc.freeze || got.PlayedToday != tc.todayYes {
				t.Errorf("got %+v, want current %d longest %d freeze %v today %v", got, tc.current, tc.longest, tc.freeze, tc.todayYes)
			}
		})
	}
}

func TestComputeEventProgress(t *testing.T) {
	t.Parallel()
	// Mon 2026-11-30 to Sun 2026-12-13: two ISO weeks.
	e := events.Event{ID: "test", Name: map[string]string{"en": "Test"}, From: day("2026-11-30"), To: day("2026-12-13")}
	span := func(from, to string, skip ...string) []time.Time {
		var out []time.Time
		for d := day(from); !d.After(day(to)); d = d.AddDate(0, 0, 1) {
			skipped := false
			for _, s := range skip {
				if d.Equal(day(s)) {
					skipped = true
				}
			}
			if !skipped {
				out = append(out, d)
			}
		}
		return out
	}
	cases := []struct {
		name   string
		played []time.Time
		today  string
		status EventStatus
		count  int
		missed int
	}{
		{name: "upcoming", today: "2026-11-29", status: EventUpcoming},
		{name: "first day open", today: "2026-11-30", status: EventActive},
		{name: "running", played: span("2026-11-30", "2026-12-03"), today: "2026-12-04", status: EventActive, count: 4},
		{name: "all played", played: span("2026-11-30", "2026-12-13"), today: "2026-12-13", status: EventCompleted, count: 14},
		{name: "last day still open", played: span("2026-11-30", "2026-12-12"), today: "2026-12-13", status: EventActive, count: 13},
		{name: "last day missed is forgiven", played: span("2026-11-30", "2026-12-12"), today: "2026-12-14", status: EventCompleted, count: 13, missed: 1},
		{name: "one miss per week", played: span("2026-11-30", "2026-12-13", "2026-12-01", "2026-12-09"), today: "2026-12-20", status: EventCompleted, count: 12, missed: 2},
		{name: "two misses in a week", played: span("2026-11-30", "2026-12-13", "2026-12-01", "2026-12-03"), today: "2026-12-04", status: EventFailed, count: 2, missed: 1},
		{name: "never played", today: "2026-12-20", status: EventFailed, missed: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ComputeEventProgress(e, tc.played, day(tc.today), always)
			if got.Status != tc.status || got.Played != tc.count || got.Missed != tc.missed || got.Total != 14 {
				t.Errorf("got %+v, want %s played %d missed %d", got, tc.status, tc.count, tc.missed)
			}
		})
	}
}
