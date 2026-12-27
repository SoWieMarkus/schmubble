package match_test

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func TestModeOf(t *testing.T) {
	want := map[string]match.Mode{"blitz": match.ModeBlitz, "marathon": match.ModeMarathon}
	for _, name := range board.GamePresets() {
		mode, ok := want[name]
		if !ok {
			mode = match.ModeClassic
		}
		if got := match.ModeOf(name); got != mode {
			t.Errorf("ModeOf(%q) = %q, want %q", name, got, mode)
		}
	}
}

func TestModeBagSizes(t *testing.T) {
	sizes := map[language.Code]map[match.Mode]int{
		language.DE: {match.ModeBlitz: 51, match.ModeClassic: 102, match.ModeMarathon: 204},
		language.EN: {match.ModeBlitz: 50, match.ModeClassic: 100, match.ModeMarathon: 200},
	}
	for code, modes := range sizes {
		lang, err := languages.GetLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		for mode, want := range modes {
			bag, err := mode.NewBag(lang)
			if err != nil {
				t.Fatal(err)
			}
			if len(*bag) != want {
				t.Errorf("%s %s: %d tiles, want %d", code, mode, len(*bag), want)
			}
		}
		// The same seed has to give the same classic game as ever.
		classic, _ := match.ModeClassic.NewBag(lang)
		plain, _ := tiles.NewBagFromLanguage(lang)
		if classic.Encode() != plain.Encode() {
			t.Errorf("%s: the classic bag differs from the bag of the language", code)
		}
	}
}
