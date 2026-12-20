package bots

import (
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestRosterIsValid(t *testing.T) {
	if len(All()) == 0 {
		t.Fatal("roster is empty")
	}
	for _, level := range Levels {
		found := false
		for _, b := range All() {
			if b.Level == level && !b.Seasonal() && !b.Retired {
				found = true
			}
		}
		if !found {
			t.Errorf("no always available bot for level %s", level)
		}
	}
	for _, b := range All() {
		data, ct, err := Avatar(b.ID, "")
		if err != nil || len(data) == 0 || ct == "" {
			t.Errorf("avatar of %s: %v", b.ID, err)
		}
		for lang := range b.Personas {
			if _, err := languages.GetLanguage(language.Code(lang)); err != nil {
				t.Errorf("bot %s has a persona for unknown language %q", b.ID, lang)
			}
			data, ct, err := Avatar(b.ID, lang)
			if err != nil || len(data) == 0 || ct == "" {
				t.Errorf("avatar of %s in %s: %v", b.ID, lang, err)
			}
		}
	}
}

func TestFor(t *testing.T) {
	b := Bot{ID: "c", Name: "Chester", Avatar: "pip.svg", Personas: map[string]Persona{
		"fr": {Name: "Monsieur Chester", Avatar: "quill.svg"},
		"de": {Name: "Herr Chester"},
	}}
	cases := []struct{ lang, name, avatar string }{
		{"", "Chester", "pip.svg"},
		{"en", "Chester", "pip.svg"},
		{"fr", "Monsieur Chester", "quill.svg"},
		{"de", "Herr Chester", "pip.svg"},
	}
	for _, c := range cases {
		got := b.For(c.lang)
		if got.Name != c.name || got.Avatar != c.avatar || got.ID != b.ID {
			t.Errorf("For(%q) = %s/%s, want %s/%s", c.lang, got.Name, got.Avatar, c.name, c.avatar)
		}
	}
	if b.Name != "Chester" {
		t.Error("For must not change the bot")
	}
}

func TestAvailableAt(t *testing.T) {
	always := Bot{ID: "a"}
	dec := Bot{ID: "d", Season: &Season{From: "12-01", To: "12-26"}}
	wrap := Bot{ID: "w", Season: &Season{From: "12-20", To: "01-06"}}
	retired := Bot{ID: "r", Retired: true}
	retiredSeasonal := Bot{ID: "rs", Retired: true, Season: &Season{From: "12-01", To: "12-26"}}
	cases := []struct {
		bot  Bot
		date string
		want bool
	}{
		{always, "2026-07-01", true},
		{dec, "2026-11-30", false},
		{dec, "2026-12-01", true},
		{dec, "2026-12-26", true},
		{dec, "2026-12-27", false},
		{wrap, "2026-12-19", false},
		{wrap, "2026-12-31", true},
		{wrap, "2027-01-06", true},
		{wrap, "2027-01-07", false},
		{retired, "2026-07-01", false},
		{retiredSeasonal, "2026-12-24", false},
	}
	for _, c := range cases {
		if got := c.bot.AvailableAt(day(c.date)); got != c.want {
			t.Errorf("%s at %s: got %v, want %v", c.bot.ID, c.date, got, c.want)
		}
	}
}

func TestParseRejectsBadRoster(t *testing.T) {
	bad := []string{
		`[{"id":"x","name":"X","avatar":"pip.svg","level":"insane"}]`,
		`[{"id":"x","name":"X","avatar":"missing.svg","level":"easy"}]`,
		`[{"id":"x","name":"X","avatar":"pip.svg","level":"easy"},{"id":"x","name":"Y","avatar":"pip.svg","level":"easy"}]`,
		`[{"id":"x","name":"X","avatar":"pip.svg","level":"easy","season":{"from":"13-01","to":"12-01"}}]`,
		`[{"id":"x","name":"X","avatar":"pip.svg","level":"easy","personas":{"fr":{"name":""}}}]`,
		`[{"id":"x","name":"X","avatar":"pip.svg","level":"easy","personas":{"fr":{"name":"Y","avatar":"missing.svg"}}}]`,
	}
	for _, b := range bad {
		if _, err := parse([]byte(b)); err == nil {
			t.Errorf("expected error for %s", b)
		}
	}
}

func TestParseRejectsUnknownSkin(t *testing.T) {
	_, err := parse([]byte(`[{"id":"x","name":"X","avatar":"pip.svg","skin":"nope","level":"easy"}]`))
	if err == nil {
		t.Fatal("expected an error for an unknown skin")
	}
	r, err := parse([]byte(`[{"id":"x","name":"X","avatar":"pip.svg","level":"easy"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if r[0].TileSkin() != cosmetics.DefaultSkin {
		t.Fatalf("a bot without skin must use the default, got %q", r[0].TileSkin())
	}
}
