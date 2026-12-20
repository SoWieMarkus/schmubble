// Package bots holds the roster of computer opponents: their names, avatars,
// tile skins, strength and the season in which they can be invited. The roster is
// bots.json, the avatars are the files in images/.
//
// A bot may appear as a different persona per game language: "personas" maps a
// language code to a name and, optionally, an avatar of its own. Games in a
// language without a persona show the bot's default name and avatar.
package bots

import (
	"embed"
	"encoding/json"
	"fmt"
	"mime"
	"path"
	"slices"
	"sync/atomic"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
)

// Levels a bot can play at, equal to the levels of internal/game.
const (
	LevelEasy   = "easy"
	LevelMedium = "medium"
	LevelHard   = "hard"
	LevelExpert = "expert"
)

// Levels lists every level, weakest first.
var Levels = []string{LevelEasy, LevelMedium, LevelHard, LevelExpert}

//go:embed bots.json
var rosterJSON []byte

//go:embed images
var imagesFS embed.FS

// RosterJSON returns bots.json as embedded, for clients that keep the
// roster offline.
func RosterJSON() []byte {
	return rosterJSON
}

// Season is a recurring yearly window in which a bot can be invited. From
// and To are "MM-DD", both inclusive. A window may wrap the new year
// ("12-20" to "01-06").
type Season struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Persona is how a bot appears in games of one language.
type Persona struct {
	Name string `json:"name"`
	// Empty means the bot's default avatar.
	Avatar string `json:"avatar,omitempty"`
}

// Bot is a computer opponent.
type Bot struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	// One of the skins users pick from (assets/cosmetics). Empty means the
	// default skin.
	Skin  string `json:"skin,omitempty"`
	Level string `json:"level"`
	// Nil for bots that can always be invited.
	Season *Season `json:"season,omitempty"`
	// A retired bot can no longer be invited. It stays in the roster so the
	// games it played keep showing its name and avatar.
	Retired bool `json:"retired,omitempty"`
	// Personas by language code, see Persona.
	Personas map[string]Persona `json:"personas,omitempty"`
}

// For returns the bot as it appears in games of the given language: with the
// name and avatar of its persona for that language, or unchanged if it has
// none.
func (b Bot) For(lang string) Bot {
	p, ok := b.Personas[lang]
	if !ok {
		return b
	}
	b.Name = p.Name
	if p.Avatar != "" {
		b.Avatar = p.Avatar
	}
	return b
}

// TileSkin is the skin on the back of the bot's tiles.
func (b Bot) TileSkin() string {
	if b.Skin == "" {
		return cosmetics.DefaultSkin
	}
	return b.Skin
}

// Seasonal tells whether the bot is only available part of the year.
func (b Bot) Seasonal() bool { return b.Season != nil }

// AvailableAt tells whether the bot can be invited at t (in UTC).
func (b Bot) AvailableAt(t time.Time) bool {
	if b.Retired {
		return false
	}
	if b.Season == nil {
		return true
	}
	today := t.UTC().Format("01-02")
	if b.Season.From <= b.Season.To {
		return b.Season.From <= today && today <= b.Season.To
	}
	return today >= b.Season.From || today <= b.Season.To
}

// rosterState is the parsed roster. It sits behind an atomic pointer so tests
// can swap it (see UsePersona) while other tests read it.
type rosterState struct {
	list []Bot
	byID map[string]Bot
}

var active atomic.Pointer[rosterState]

func newRosterState(r []Bot) *rosterState {
	s := &rosterState{list: r, byID: make(map[string]Bot, len(r))}
	for _, b := range r {
		s.byID[b.ID] = b
	}
	return s
}

func init() {
	r, err := parse(rosterJSON)
	if err != nil {
		panic("invalid bot roster: " + err.Error())
	}
	active.Store(newRosterState(r))
}

func parse(data []byte) ([]Bot, error) {
	var r []Bot
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, b := range r {
		switch {
		case b.ID == "" || b.Name == "":
			return nil, fmt.Errorf("bot %q needs an id and a name", b.ID)
		case seen[b.ID]:
			return nil, fmt.Errorf("duplicate bot id %q", b.ID)
		case !slices.Contains(Levels, b.Level):
			return nil, fmt.Errorf("bot %q has unknown level %q", b.ID, b.Level)
		}
		seen[b.ID] = true
		if _, err := imagesFS.ReadFile("images/" + b.Avatar); err != nil {
			return nil, fmt.Errorf("bot %q: avatar %q not found", b.ID, b.Avatar)
		}
		if !cosmetics.SkinExists(b.TileSkin()) {
			return nil, fmt.Errorf("bot %q: skin %q not found", b.ID, b.Skin)
		}
		for lang, p := range b.Personas {
			if lang == "" || p.Name == "" {
				return nil, fmt.Errorf("bot %q: persona %q needs a language and a name", b.ID, lang)
			}
			if p.Avatar == "" {
				continue
			}
			if _, err := imagesFS.ReadFile("images/" + p.Avatar); err != nil {
				return nil, fmt.Errorf("bot %q: avatar %q of persona %q not found", b.ID, p.Avatar, lang)
			}
		}
		if b.Season != nil && (!validDay(b.Season.From) || !validDay(b.Season.To)) {
			return nil, fmt.Errorf("bot %q: season must be MM-DD", b.ID)
		}
	}
	return r, nil
}

func validDay(s string) bool {
	_, err := time.Parse("01-02", s)
	return err == nil
}

// All returns every bot of the roster, also those out of season.
func All() []Bot { return active.Load().list }

// Get returns the bot with the given id.
func Get(id string) (Bot, bool) {
	b, ok := active.Load().byID[id]
	return b, ok
}

// Available returns the bots that can be invited at t.
func Available(t time.Time) []Bot {
	out := []Bot{}
	for _, b := range active.Load().list {
		if b.AvailableAt(t) {
			out = append(out, b)
		}
	}
	return out
}

// Avatar returns the avatar image of the bot with the given id, as it appears
// in games of the given language (see Bot.For), and its content type.
func Avatar(id, lang string) ([]byte, string, error) {
	b, ok := active.Load().byID[id]
	if !ok {
		return nil, "", fmt.Errorf("unknown bot %q", id)
	}
	b = b.For(lang)
	data, err := imagesFS.ReadFile("images/" + b.Avatar)
	if err != nil {
		return nil, "", err
	}
	ct := mime.TypeByExtension(path.Ext(b.Avatar))
	if ct == "" {
		ct = "application/octet-stream"
	}
	return data, ct, nil
}
