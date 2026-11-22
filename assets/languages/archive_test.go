package languages

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// TestPublishedArchive checks the embedded archive: every entry has its file,
// the file has the listed id and no entry is a current dictionary.
func TestPublishedArchive(t *testing.T) {
	t.Parallel()
	entries, err := Archive()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range entries {
		current, err := GetLanguage(e.Language)
		if err != nil {
			t.Errorf("%s: unknown language", e.File())
			continue
		}
		if e.ID == current.DictionaryID {
			t.Errorf("%s: the current dictionary must not be archived", e.File())
		}
		if seen[e.File()] {
			t.Errorf("%s: listed twice", e.File())
		}
		seen[e.File()] = true
		if e.SupersededAt.IsZero() {
			t.Errorf("%s: missing supersededAt", e.File())
		}
		raw, err := fs.ReadFile(currentArchive().fsys, e.File())
		if err != nil {
			t.Errorf("%s: %v", e.File(), err)
			continue
		}
		if got := content.ID(raw); got != e.ID {
			t.Errorf("%s: file has id %s", e.File(), got)
		}
	}
}

func TestGetLanguageWithDictionary(t *testing.T) {
	t.Parallel()
	current, err := GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	if current.DictionaryID == "" {
		t.Fatal("languages must know the id of their dictionary")
	}
	got, err := GetLanguageWithDictionary(language.DE, current.DictionaryID)
	if err != nil || got != current {
		t.Fatalf("expected the current language, got %v", err)
	}
	if _, err := GetLanguageWithDictionary(language.DE, "0000000000000000"); !errors.Is(err, ErrDictionaryNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if _, ok := Superseded(language.DE, current.DictionaryID); ok {
		t.Fatal("the current dictionary is not superseded")
	}
}

func TestArchiveLanguage(t *testing.T) {
	t.Parallel()
	current, err := GetLanguage(language.EN)
	if err != nil {
		t.Fatal(err)
	}
	old, err := language.NewDAWG("OLD", "WORD")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := old.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	id := content.ID(raw)
	const badID = "badbadbadbadbad0"
	index := `[{"language":"en","id":"` + id + `","supersededAt":"2026-01-01T00:00:00Z"},` +
		`{"language":"en","id":"` + badID + `","supersededAt":"2026-01-01T00:00:00Z"}]`
	a := newArchive(fstest.MapFS{
		ArchiveIndex: {Data: []byte(index)},
		ArchivedDictionary{Language: language.EN, ID: id}.File():    {Data: raw},
		ArchivedDictionary{Language: language.EN, ID: badID}.File(): {Data: raw},
	})

	l, err := a.language(current, id)
	if err != nil {
		t.Fatal(err)
	}
	if !l.HasWord("OLD") || l.HasWord("HOUSE") || l.DictionaryID != id || l.LetterScores['Q'] != current.LetterScores['Q'] {
		t.Fatalf("expected the old dictionary with the current letters, got %+v", l)
	}
	if again, err := a.language(current, id); err != nil || again != l {
		t.Fatal("expected the cached language")
	}
	if !current.HasWord("HOUSE") {
		t.Fatal("the current language must not change")
	}
	if _, err := a.language(current, badID); err == nil {
		t.Fatal("expected an error for a file whose content does not match its id")
	}
	if _, err := a.language(current, "1111111111111111"); !errors.Is(err, ErrDictionaryNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if e, err := a.find(language.EN, id); err != nil || e.SupersededAt.Year() != 2026 {
		t.Fatalf("expected the entry, got %+v, %v", e, err)
	}
}
