package levels

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

func TestPublishedLevels(t *testing.T) {
	for _, code := range languages.GetAvailableLanguageCodes() {
		list := List(string(code))
		if len(list) == 0 {
			t.Errorf("%s: no levels", code)
		}
		for _, l := range list {
			b, rack, err := l.Position()
			if err != nil {
				t.Errorf("%s: %v", code, err)
				continue
			}
			if len(b.GetState()) == 0 {
				t.Errorf("%s level %d: empty board", code, l.Number)
			}
			if len(rack) != level.RackSize {
				t.Errorf("%s level %d: rack has %d tiles", code, l.Number, len(rack))
			}
			if !l.Legacy && !l.Thresholds.Valid() {
				t.Errorf("%s level %d: invalid thresholds %+v", code, l.Number, l.Thresholds)
			}
			if l.PositionID != l.ComputePositionID() {
				t.Errorf("%s level %d: position id %q does not match the position", code, l.Number, l.PositionID)
			}
		}
	}
}

// TestLevelsUseKnownPresets fails when a level names a board preset that was
// removed: give such levels a new position with the level generator's -replace.
func TestLevelsUseKnownPresets(t *testing.T) {
	known := map[string]bool{}
	for _, name := range board.Presets() {
		known[name] = true
	}
	for _, code := range languages.GetAvailableLanguageCodes() {
		for _, l := range List(string(code)) {
			if !known[l.Preset] {
				t.Errorf("%s level %d: unknown board preset %q", code, l.Number, l.Preset)
			}
		}
	}
}

// TestLevelsMatchDictionary fails when a dictionary changed but the levels
// were not rated with it: their thresholds may be wrong. Run
// `go run ./tools/level_generator -rerate -language <code>` to fix it.
func TestLevelsMatchDictionary(t *testing.T) {
	for _, code := range languages.GetAvailableLanguageCodes() {
		lang, err := languages.GetLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		stale := 0
		for _, l := range List(string(code)) {
			if l.DictionaryID != lang.DictionaryID {
				stale++
			}
		}
		if stale > 0 {
			t.Errorf("%s: %d levels were rated with another dictionary than %s, run the level generator with -rerate", code, stale, lang.DictionaryID)
		}
	}
}

// TestLevelsAvoidBlockedWords checks the words on the board and the words
// of the best moves of every level against blocklist/<code>.txt.
func TestLevelsAvoidBlockedWords(t *testing.T) {
	for _, code := range languages.GetAvailableLanguageCodes() {
		raw, err := os.ReadFile(filepath.Join("blocklist", string(code)+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		blocklist := level.ParseBlocklist(string(raw))
		lang, err := languages.GetLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range List(string(code)) {
			b, rack, err := l.Position()
			if err != nil {
				t.Fatal(err)
			}
			words := level.Words(b, nil)
			for _, m := range solver.NewSolver(b, lang).Solve(rack) {
				if m.Score == l.Thresholds.Champion {
					words = append(words, level.Words(b, m.Placements)...)
				}
			}
			blocked := []string{}
			for _, w := range words {
				if _, ok := blocklist.Blocked(w); ok {
					blocked = append(blocked, w)
				}
			}
			if len(blocked) > 0 {
				t.Errorf("%s level %d shows blocked words %v", code, l.Number, blocked)
			}
		}
	}
}

func TestGet(t *testing.T) {
	l, err := Get(string(language.DE), 1)
	if err != nil || l.Number != 1 {
		t.Fatalf("expected level 1, got %d, %v", l.Number, err)
	}
	for _, n := range []int{0, len(List(string(language.DE))) + 1} {
		if _, err := Get(string(language.DE), n); !errors.Is(err, ErrLevelNotFound) {
			t.Errorf("level %d: expected not found, got %v", n, err)
		}
	}
	if _, err := Get("xx", 1); !errors.Is(err, ErrLevelNotFound) {
		t.Errorf("unknown language: expected not found, got %v", err)
	}
}

func TestParseRejectsGaps(t *testing.T) {
	if _, err := Parse([]byte(`{"language":"de","levels":[{"number":2}]}`)); err == nil {
		t.Fatal("expected an error for a level numbered 2 at the first position")
	}
}
