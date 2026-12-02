package daily

import (
	"time"

	"github.com/SoWieMarkus/schmubble/assets/events"
)

// FreezeDays is the span of the freeze: a missed day is forgiven when no
// other missed day was forgiven in the FreezeDays-1 days before it, so any
// FreezeDays days in a row hold at most one forgiven miss.
const FreezeDays = 7

// Streak is how many days in a row a player played a daily challenge, in
// any language. A missed day is forgiven (frozen) when no other missed day
// was forgiven in the 6 days before it: it keeps the streak alive but does
// not add to it. Days without any challenge on the server count neither
// way, and neither does today while it is not played yet.
type Streak struct {
	// Days played in the running streak, 0 when it is broken.
	Current int
	// The longest streak ever.
	Longest int
	// Whether today is played already.
	PlayedToday bool
	// Whether a day missed now would be forgiven: the running streak has
	// no forgiven miss in the last FreezeDays-1 days.
	FreezeAvailable bool
	// The last FreezeDays days, oldest first, ending today.
	Days []StreakDay
}

// DayState is what a day looks like in the streak.
type DayState string

const (
	// A challenge was played.
	DayPlayed DayState = "played"
	// Missed, but forgiven: the streak went on.
	DayFrozen DayState = "frozen"
	// Missed and not forgiven: the streak broke.
	DayMissed DayState = "missed"
	// No challenge that day, or before the first played day.
	DayNone DayState = "none"
	// Today, not played yet.
	DayOpen DayState = "open"
)

// StreakDay is one day of the streak.
type StreakDay struct {
	Date  time.Time
	State DayState
	// Icon of the event of the day, empty outside events or for the flame.
	Icon string
}

// HasChallenge reports whether there was a challenge on a day in any
// language. Days without one are neither played nor missed.
type HasChallenge func(day time.Time) bool

// within reports whether later is less than FreezeDays days after earlier.
func within(earlier, later time.Time) bool {
	return !earlier.IsZero() && later.Before(earlier.AddDate(0, 0, FreezeDays))
}

// ComputeStreak computes the streak of a player from the days they played
// (midnight UTC, any order). The streak is the number of played days in the
// longest window ending today in which forgiven misses are at least
// FreezeDays apart.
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
	missing := func(day time.Time) bool { return !set[day] && !day.Equal(today) && has(day) }

	// The window starts at start; frozen is its latest forgiven miss.
	start, frozen := first, time.Time{}
	count := 0
	if len(set) > 0 {
		for day := first; !day.After(today); day = day.AddDate(0, 0, 1) {
			switch {
			case set[day]:
				count++
			case missing(day):
				if within(frozen, day) {
					// Two misses too close: the window now starts after the
					// earlier one, this one is its forgiven miss.
					for d := start; !d.After(frozen); d = d.AddDate(0, 0, 1) {
						if set[d] {
							count--
						}
					}
					start = frozen.AddDate(0, 0, 1)
				}
				frozen = day
			}
			s.Longest = max(s.Longest, count)
		}
	}
	s.Current = count
	s.FreezeAvailable = count > 0 && !within(frozen, today)

	s.Days = make([]StreakDay, FreezeDays)
	for i := range s.Days {
		day := today.AddDate(0, 0, i-FreezeDays+1)
		state := DayNone
		switch {
		case set[day]:
			state = DayPlayed
		case day.Equal(today):
			state = DayOpen
		case len(set) == 0 || day.Before(first) || !missing(day):
		case count > 0 && !day.Before(start):
			state = DayFrozen
		default:
			state = DayMissed
		}
		s.Days[i] = StreakDay{Date: day, State: state}
		if e, ok := events.On(day); ok {
			s.Days[i].Icon = e.Icon
		}
	}
	return s
}

// EventStatus is how far a player got in an event.
type EventStatus string

const (
	// The event has not started yet.
	EventUpcoming EventStatus = "upcoming"
	// The event runs and the player can still complete it.
	EventActive EventStatus = "active"
	// The player played every day, with forgiven misses at least
	// FreezeDays apart.
	EventCompleted EventStatus = "completed"
	// The player missed two days less than FreezeDays apart.
	EventFailed EventStatus = "failed"
)

// EventProgress is the progress of a player in an event.
type EventProgress struct {
	Event events.Event
	// Days played so far.
	Played int
	// Days of the event.
	Total int
	// Forgiven missed days, at least FreezeDays apart.
	Missed int
	Status EventStatus
}

// ComputeEventProgress applies the streak rule to the days of an event: a
// player completes it by playing every day, with forgiven misses at least
// FreezeDays apart. The result is final (completed or failed) as soon as nothing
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
	var frozen time.Time
	for day := e.From; !day.After(e.To) && !day.After(today); day = day.AddDate(0, 0, 1) {
		switch {
		case set[day]:
			p.Played++
		case day.Equal(today), !has(day):
		default:
			if within(frozen, day) {
				p.Status = EventFailed
				return p
			}
			frozen = day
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
