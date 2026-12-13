// Package events holds the special periods of the daily challenges, such as
// an Advent calendar. The challenges of an event day get its name and a
// number ("Advent #1"), and players who play every day of an event (with
// forgiven misses at least 7 days apart, like the streak) earn its skin. A
// played event day shows the icon of the event instead of the flame. Event skins
// cannot be unlocked with XP and stay hidden from everyone who does not own
// them.
package events

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
)

const dateLayout = "2006-01-02"

//go:embed icons.json
var iconsJSON []byte

// icons are the icons an event can have, by name: SVG paths on a 24 px grid,
// stroked 2 px wide with round ends like the lucide icons. The clients get
// the paths with the events and draw them, so a new icon needs no client
// update.
var icons = mustParseIcons(iconsJSON)

// svgPath matches path data made only of SVG path commands and numbers.
var svgPath = regexp.MustCompile(`^[MmLlHhVvCcSsQqTtAaZz0-9.,\s-]+$`)

func mustParseIcons(raw []byte) map[string][]string {
	list, err := ParseIcons(raw)
	if err != nil {
		panic("failed to read event icons: " + err.Error())
	}
	return list
}

// ParseIcons reads an icon file and checks that every icon has paths and
// that they look like SVG path data.
func ParseIcons(raw []byte) (map[string][]string, error) {
	var file struct {
		Icons map[string][]string `json:"icons"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	for name, paths := range file.Icons {
		if name == "" {
			return nil, fmt.Errorf("icon without name")
		}
		if len(paths) == 0 {
			return nil, fmt.Errorf("icon %s: no paths", name)
		}
		for i, d := range paths {
			if !svgPath.MatchString(d) {
				return nil, fmt.Errorf("icon %s: %q is no SVG path", name, d)
			}
			// The website keys the paths by their data.
			if slices.Contains(paths[:i], d) {
				return nil, fmt.Errorf("icon %s: duplicate path %q", name, d)
			}
		}
	}
	return file.Icons, nil
}

// IconPaths returns the SVG paths of an icon, nil for an unknown or empty
// name.
func IconPaths(name string) []string {
	return icons[name]
}

// Event is a period of daily challenges.
type Event struct {
	ID string
	// Name by language code, for example {"en": "Advent"}.
	Name map[string]string
	// First and last day, both inclusive, at midnight UTC.
	From, To time.Time
	// Skin earned by completing the event. Empty when there is none (yet).
	Skin string
	// Icon shown instead of the flame on played event days, a name from
	// icons.json. Empty for the flame.
	Icon string
}

// Contains reports whether day lies within the event.
func (e Event) Contains(day time.Time) bool {
	return !day.Before(e.From) && !day.After(e.To)
}

// Day returns the number of day within the event, 1 for its first day.
func (e Event) Day(day time.Time) int {
	return int(day.Sub(e.From).Hours()/24) + 1
}

// Days returns the number of days of the event.
func (e Event) Days() int {
	return e.Day(e.To)
}

// NameIn returns the name of the event in a language, the English one when
// there is no translation.
func (e Event) NameIn(code string) string {
	if n, ok := e.Name[code]; ok {
		return n
	}
	return e.Name["en"]
}

type rawEvent struct {
	ID   string            `json:"id"`
	Name map[string]string `json:"name"`
	From string            `json:"from"`
	To   string            `json:"to"`
	Skin string            `json:"skin"`
	Icon string            `json:"icon"`
}

//go:embed events.json
var eventsJSON []byte

var all []Event

func init() {
	list, err := Parse(eventsJSON)
	if err != nil {
		panic("failed to read events: " + err.Error())
	}
	all = list
}

// Parse reads an event file and checks it: unique ids, an English name,
// valid periods that do not overlap, skins that exist and known icons.
func Parse(raw []byte) ([]Event, error) {
	var file struct {
		Events []rawEvent `json:"events"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	list := make([]Event, 0, len(file.Events))
	for _, r := range file.Events {
		if r.ID == "" {
			return nil, fmt.Errorf("event without id")
		}
		if slices.ContainsFunc(list, func(e Event) bool { return e.ID == r.ID }) {
			return nil, fmt.Errorf("event %s: duplicate id", r.ID)
		}
		if r.Name["en"] == "" {
			return nil, fmt.Errorf("event %s: needs an English name", r.ID)
		}
		from, err := time.Parse(dateLayout, r.From)
		if err != nil {
			return nil, fmt.Errorf("event %s: from: %w", r.ID, err)
		}
		to, err := time.Parse(dateLayout, r.To)
		if err != nil {
			return nil, fmt.Errorf("event %s: to: %w", r.ID, err)
		}
		if to.Before(from) {
			return nil, fmt.Errorf("event %s: ends before it starts", r.ID)
		}
		if r.Skin != "" && (r.Skin == cosmetics.DefaultSkin || !cosmetics.SkinExists(r.Skin)) {
			return nil, fmt.Errorf("event %s: skin %q does not exist in assets/cosmetics", r.ID, r.Skin)
		}
		if _, ok := icons[r.Icon]; r.Icon != "" && !ok {
			return nil, fmt.Errorf("event %s: icon %q does not exist in icons.json", r.ID, r.Icon)
		}
		e := Event{ID: r.ID, Name: r.Name, From: from, To: to, Skin: r.Skin, Icon: r.Icon}
		for _, other := range list {
			if !e.To.Before(other.From) && !other.To.Before(e.From) {
				return nil, fmt.Errorf("event %s overlaps %s", e.ID, other.ID)
			}
		}
		list = append(list, e)
	}
	slices.SortFunc(list, func(a, b Event) int { return a.From.Compare(b.From) })
	return list, nil
}

// All returns every event, earliest first.
func All() []Event {
	return all
}

// On returns the event day lies in.
func On(day time.Time) (Event, bool) {
	for _, e := range all {
		if e.Contains(day) {
			return e, true
		}
	}
	return Event{}, false
}

// Get returns an event by id.
func Get(id string) (Event, bool) {
	for _, e := range all {
		if e.ID == id {
			return e, true
		}
	}
	return Event{}, false
}

// IsRewardSkin reports whether a skin is earned by an event. Such skins are
// exclusive: they cannot be unlocked with XP and are hidden from players who
// do not own them.
func IsRewardSkin(name string) bool {
	return slices.ContainsFunc(all, func(e Event) bool { return e.Skin != "" && e.Skin == name })
}
