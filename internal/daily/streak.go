package daily

import (
	"time"

	"github.com/SoWieMarkus/schmubble/assets/events"
)

// Streak is how many days in a row a player played a daily challenge, in
// any language. In every ISO week (Monday to Sunday, UTC) one missed day is
// forgiven: it keeps the streak alive but does not add to it. Days without
// any challenge on the server count neither way, and neither does today
// while it is not played yet.
type Streak struct {
	// Days played in the running streak, 0 when it is broken.
	Current int
	// The longest streak ever.
	Longest int
	// Whether today is played already.
	PlayedToday bool
	// Whether the running streak used the forgiven day of this week.
	FreezeUsedThisWeek bool
}

// HasChallenge reports whether there was a challenge on a day in any
// language. Days without one are neither played nor missed.
type HasChallenge func(day time.Time) bool

type isoWeek struct{ year, week int }

func weekOf(day time.Time) isoWeek {
	y, w := day.ISOWeek()
	return isoWeek{y, w}
}

// ComputeStreak computes the streak of a player from the days they played
// (midnight UTC, any order). It slides a window over every day from the
// first played day to today: a window may hold at most one missed day per
// ISO week, the streak is the number of played days in the window ending
// today.
func ComputeStreak(played []time.Time, today time.Time, has HasChallenge) Streak {
	set := make(map[time.Time]bool, len(played))
	first := today
	for _, d := range played {
		d = truncate(d)
		if d.After(today) {
			continue
		}
		set[d] = true
		if d.Before(first) {
			first = d
		}
	}
	s := Streak{PlayedToday: set[today]}
	if len(set) == 0 {
		return s
	}

	start := first
	count := 0
	missed := map[isoWeek][]time.Time{}
	missing := func(day time.Time) bool { return !set[day] && !day.Equal(today) && has(day) }
	for day := first; !day.After(today); day = day.AddDate(0, 0, 1) {
		switch {
		case set[day]:
			count++
		case missing(day):
			w := weekOf(day)
			missed[w] = append(missed[w], day)
			if len(missed[w]) < 2 {
				break
			}
			// Second miss in a week: the window now starts after the
			// first one.
			cut := missed[w][0]
			for d := start; !d.After(cut); d = d.AddDate(0, 0, 1) {
				if set[d] {
					count--
				}
				if missing(d) {
					dw := weekOf(d)
					missed[dw] = missed[dw][1:]
					if len(missed[dw]) == 0 {
						delete(missed, dw)
					}
				}
			}
			start = cut.AddDate(0, 0, 1)
		}
		s.Longest = max(s.Longest, count)
	}
	s.Current = count
	s.FreezeUsedThisWeek = count > 0 && len(missed[weekOf(today)]) > 0
	return s
}

// EventStatus is how far a player got in an event.
type EventStatus string

const (
	// The event has not started yet.
	EventUpcoming EventStatus = "upcoming"
	// The event runs and the player can still complete it.
	EventActive EventStatus = "active"
	// The player played every day, missing at most one per ISO week.
	EventCompleted EventStatus = "completed"
	// The player missed two days in one week.
	EventFailed EventStatus = "failed"
)

// EventProgress is the progress of a player in an event.
type EventProgress struct {
	Event events.Event
	// Days played so far.
	Played int
	// Days of the event.
	Total int
	// Forgiven missed days, at most one per ISO week.
	Missed int
	Status EventStatus
}

// ComputeEventProgress applies the streak rule to the days of an event: a
// player completes it by playing every day, missing at most one day per ISO
// week. The result is final (completed or failed) as soon as nothing
// remaining can change it.
func ComputeEventProgress(e events.Event, played []time.Time, today time.Time, has HasChallenge) EventProgress {
	p := EventProgress{Event: e, Total: e.Days(), Status: EventActive}
	if today.Before(e.From) {
		p.Status = EventUpcoming
		return p
	}
	set := make(map[time.Time]bool, len(played))
	for _, d := range played {
		set[truncate(d)] = true
	}
	missed := map[isoWeek]int{}
	for day := e.From; !day.After(e.To) && !day.After(today); day = day.AddDate(0, 0, 1) {
		switch {
		case set[day]:
			p.Played++
		case day.Equal(today), !has(day):
		default:
			w := weekOf(day)
			missed[w]++
			if missed[w] > 1 {
				p.Status = EventFailed
				return p
			}
			p.Missed++
		}
	}
	if today.After(e.To) || (today.Equal(e.To) && set[today]) {
		p.Status = EventCompleted
	}
	return p
}

func truncate(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
