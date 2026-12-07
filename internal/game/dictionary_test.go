package game

import (
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

func TestNewGamePinsCurrentDictionary(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me := f.user("anna")
	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	g, err := f.st.GetGame(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	current, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	if g.Dictionary == "" || g.Dictionary != current.DictionaryID {
		t.Fatalf("expected the game to keep dictionary %s, got %q", current.DictionaryID, g.Dictionary)
	}
}

// TestGameLanguage is not parallel: it replaces the archive of dictionaries.
func TestGameLanguage(t *testing.T) {
	ids := languages.UseFakeArchive(t, languages.FakeDictionary{
		Language: language.DE, Words: []string{"QXZ"}, SupersededAt: time.Now(),
	})
	current, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}

	// A game keeps playing with the dictionary it started with.
	lang, err := gameLanguage(store.Game{ID: 1, Language: "de", Dictionary: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	if lang.DictionaryID != ids[0] || !lang.HasWord("QXZ") || lang.HasWord("HAUS") {
		t.Fatalf("expected the archived dictionary, got %s", lang.DictionaryID)
	}

	// Older games and games whose dictionary is gone use the current one.
	for _, dict := range []string{"", "0000000000000000"} {
		lang, err := gameLanguage(store.Game{ID: 2, Language: "de", Dictionary: dict})
		if err != nil || lang != current {
			t.Fatalf("dictionary %q: expected the current language, got %v", dict, err)
		}
	}

	if _, err := gameLanguage(store.Game{ID: 3, Language: "xx"}); err == nil {
		t.Fatal("expected an error for an unknown language")
	}
}
