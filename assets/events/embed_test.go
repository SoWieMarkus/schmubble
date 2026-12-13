package events

import (
	"strings"
	"testing"
	"time"
)

func TestPublishedEvents(t *testing.T) {
	t.Parallel()
	if _, err := Parse(eventsJSON); err != nil {
		t.Fatal(err)
	}
	e, ok := Get("advent-2026")
	if !ok {
		t.Fatal("advent-2026 is published")
	}
	if e.Icon != "santa-hat" {
		t.Errorf("advent shows the santa hat, got %q", e.Icon)
	}
	if len(IconPaths(e.Icon)) == 0 {
		t.Error("the santa hat has paths")
	}
	if e.Days() != 24 {
		t.Errorf("advent has 24 days, got %d", e.Days())
	}
	dec1 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if got, ok := On(dec1); !ok || got.ID != e.ID || got.Day(dec1) != 1 {
		t.Errorf("Dec 1 is Advent #1, got %v %v", got.ID, ok)
	}
	if _, ok := On(dec1.AddDate(0, 0, 24)); ok {
		t.Error("Dec 25 is no advent day")
	}
}

func TestParseIcons(t *testing.T) {
	t.Parallel()
	if _, err := ParseIcons(iconsJSON); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"no paths":   `{"icons":{"a":[]}}`,
		"no path":    `{"icons":{"a":["<script>"]}}`,
		"empty name": `{"icons":{"":["M1 1h1"]}}`,
		"duplicate":  `{"icons":{"a":["M1 1h1","M1 1h1"]}}`,
	}
	for name, raw := range cases {
		if _, err := ParseIcons([]byte(raw)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if IconPaths("") != nil || IconPaths("nope") != nil {
		t.Error("unknown icons have no paths")
	}
}

func TestParseRejects(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"duplicate": `{"events":[{"id":"a","name":{"en":"A"},"from":"2026-01-01","to":"2026-01-02"},{"id":"a","name":{"en":"A"},"from":"2026-02-01","to":"2026-02-02"}]}`,
		"overlap":   `{"events":[{"id":"a","name":{"en":"A"},"from":"2026-01-01","to":"2026-01-10"},{"id":"b","name":{"en":"B"},"from":"2026-01-10","to":"2026-01-12"}]}`,
		"backwards": `{"events":[{"id":"a","name":{"en":"A"},"from":"2026-01-10","to":"2026-01-01"}]}`,
		"no name":   `{"events":[{"id":"a","name":{"de":"A"},"from":"2026-01-01","to":"2026-01-02"}]}`,
		"skin":      `{"events":[{"id":"a","name":{"en":"A"},"from":"2026-01-01","to":"2026-01-02","skin":"nope"}]}`,
		"default":   `{"events":[{"id":"a","name":{"en":"A"},"from":"2026-01-01","to":"2026-01-02","skin":"default"}]}`,
		"icon":      `{"events":[{"id":"a","name":{"en":"A"},"from":"2026-01-01","to":"2026-01-02","icon":"nope"}]}`,
	}
	for name, raw := range cases {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	list, err := Parse([]byte(`{"events":[{"id":"b","name":{"en":"B"},"from":"2026-03-01","to":"2026-03-02","skin":"wood"},{"id":"a","name":{"en":"A","de":"Ä"},"from":"2026-01-01","to":"2026-01-02"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if list[0].ID != "a" || list[1].Skin != "wood" {
		t.Errorf("events are sorted by start: %+v", list)
	}
	if list[0].NameIn("de") != "Ä" || !strings.EqualFold(list[0].NameIn("fr"), "a") {
		t.Errorf("names: %q %q", list[0].NameIn("de"), list[0].NameIn("fr"))
	}
}
