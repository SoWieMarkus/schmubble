package language

import (
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/content"
)

func TestParseMeta(t *testing.T) {
	t.Parallel()
	valid := `{"code":"xx","alphabet":"AB","joker":1,"letters":{"A":{"score":1,"count":3},"B":{"score":4,"count":1}}}`
	m, err := ParseMeta([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	dict, err := NewDAWG("AB", "BA")
	if err != nil {
		t.Fatal(err)
	}
	lang := m.Language(dict)
	if lang.Code != "xx" || string(lang.Alphabet) != "AB" || lang.Joker != 1 || lang.LetterScores['B'] != 4 || lang.LetterDistribution['A'] != 3 || !lang.HasWord("BA") {
		t.Fatalf("unexpected language %+v", lang)
	}

	for name, data := range map[string]string{
		"not json":       `{`,
		"no code":        `{"alphabet":"A","letters":{"A":{"score":1,"count":1}}}`,
		"no alphabet":    `{"code":"xx","letters":{}}`,
		"missing letter": `{"code":"xx","alphabet":"AB","letters":{"A":{"score":1,"count":1}}}`,
		"extra letter":   `{"code":"xx","alphabet":"A","letters":{"A":{"score":1,"count":1},"C":{"score":1,"count":1}}}`,
		"twice":          `{"code":"xx","alphabet":"AA","letters":{"A":{"score":1,"count":1}}}`,
		"negative":       `{"code":"xx","alphabet":"A","letters":{"A":{"score":-1,"count":1}}}`,
		"negative joker": `{"code":"xx","alphabet":"A","joker":-1,"letters":{"A":{"score":1,"count":1}}}`,
	} {
		if _, err := ParseMeta([]byte(data)); !errors.Is(err, ErrInvalidMeta) {
			t.Errorf("%s: expected ErrInvalidMeta, got %v", name, err)
		}
	}
}

func TestNew(t *testing.T) {
	t.Parallel()
	d, err := NewDAWG("AB")
	if err != nil {
		t.Fatal(err)
	}
	dict, err := d.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	lang, err := New([]byte(`{"code":"xx","alphabet":"AB","letters":{"A":{"score":1,"count":1},"B":{"score":1,"count":1}}}`), dict)
	if err != nil {
		t.Fatal(err)
	}
	if !lang.HasWord("AB") {
		t.Fatal("dictionary not loaded")
	}
	if lang.DictionaryID != content.ID(dict) {
		t.Fatalf("unexpected dictionary id %q", lang.DictionaryID)
	}
	if _, err := New([]byte(`{"code":"xx","alphabet":"A","letters":{"A":{"score":1,"count":1}}}`), []byte("nope")); err == nil {
		t.Fatal("expected an error for a broken dictionary")
	}
}
