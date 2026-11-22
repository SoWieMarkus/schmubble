package levels

import (
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/level"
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
