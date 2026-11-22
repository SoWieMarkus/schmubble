package rules_test

import (
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func row(r, c int, word string) []rules.PlacementInput {
	in := []rules.PlacementInput{}
	for i, l := range []rune(word) {
		in = append(in, rules.PlacementInput{Row: r, Column: c + i, Letter: string(l)})
	}
	return in
}

func TestEvaluate(t *testing.T) {
	t.Parallel()
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	b, err := board.Default()
	if err != nil {
		t.Fatal(err)
	}
	rack := tiles.Rack{}
	for _, l := range "HAUSXY" {
		rack = append(rack, tiles.NewTile(l, lang.LetterScores[l]))
	}
	rack = append(rack, tiles.Joker())

	placements, result, err := rules.Evaluate(lang, b, rack, row(7, 7, "haus"))
	if err != nil {
		t.Fatal(err)
	}
	if len(placements) != 4 || result.Score <= 0 {
		t.Fatalf("unexpected result %+v", result)
	}
	if words := rules.WordsOf(result); len(words) != 1 || words[0].Word != "HAUS" {
		t.Fatalf("unexpected words %+v", words)
	}

	joker := row(7, 7, "HAUS")
	joker[0].IsJoker = true
	jokerPlacements, _, err := rules.Evaluate(lang, b, rack, joker)
	if err != nil {
		t.Fatalf("joker placement failed: %v", err)
	}
	if first := jokerPlacements[0].Tile; !first.IsJoker || first.Score != 0 || first.Letter != 'H' {
		t.Fatalf("expected a scoreless joker standing for H, got %+v", first)
	}

	for _, tt := range []struct {
		name  string
		input []rules.PlacementInput
		code  string
	}{
		{"nothing", nil, rules.CodeNoTiles},
		{"letter not on rack", row(7, 7, "QQ"), rules.CodeTileNotInRack},
		{"unknown letter", []rules.PlacementInput{{Row: 7, Column: 7, Letter: "ß"}}, rules.CodeUnknownLetter},
		{"outside", []rules.PlacementInput{{Row: 7, Column: 15, Letter: "H"}}, rules.CodeOutsideBoard},
		{"same cell", []rules.PlacementInput{{Row: 7, Column: 7, Letter: "H"}, {Row: 7, Column: 7, Letter: "A"}}, rules.CodeDuplicateCell},
		{"diagonal", []rules.PlacementInput{{Row: 7, Column: 7, Letter: "H"}, {Row: 8, Column: 8, Letter: "A"}}, rules.CodeNotInLine},
		{"gap", []rules.PlacementInput{{Row: 7, Column: 7, Letter: "H"}, {Row: 7, Column: 9, Letter: "A"}}, rules.CodeNotContiguous},
		{"away from start", row(0, 0, "HAUS"), rules.CodeNotConnected},
		{"single tile", []rules.PlacementInput{{Row: 7, Column: 7, Letter: "H"}}, rules.CodeWordTooShort},
		{"no word", row(7, 7, "SUAH"), rules.CodeInvalidWord},
	} {
		_, _, err := rules.Evaluate(lang, b, rack, tt.input)
		var invalid *rules.InvalidMove
		if !errors.As(err, &invalid) || invalid.Code != tt.code {
			t.Errorf("%s: expected %s, got %v", tt.name, tt.code, err)
		}
	}
}

func TestExchangeTiles(t *testing.T) {
	t.Parallel()
	lang, err := languages.GetLanguage(language.EN)
	if err != nil {
		t.Fatal(err)
	}
	rack := tiles.Rack{tiles.NewTile('Q', 10), tiles.Joker()}

	got, err := rules.ExchangeTiles(lang, rack, 10, []rules.TileInput{{Letter: "q"}, {IsJoker: true}})
	if err != nil || len(got) != 2 || got[0].Letter != 'Q' || !got[1].IsJoker {
		t.Fatalf("unexpected exchange %v, %v", got, err)
	}
	if _, err := rules.ExchangeTiles(lang, rack, 10, nil); !errors.Is(err, rules.ErrNoTilesToExchange) {
		t.Fatalf("expected no tiles, got %v", err)
	}
	if _, err := rules.ExchangeTiles(lang, rack, 10, []rules.TileInput{{Letter: "Z"}}); !errors.Is(err, rules.ErrTileNotInRack) {
		t.Fatalf("expected tile not in rack, got %v", err)
	}
	if _, err := rules.ExchangeTiles(lang, rack, 2, []rules.TileInput{{Letter: "Q"}, {IsJoker: true}}); !errors.Is(err, rules.ErrExchangeNotPossible) {
		t.Fatalf("expected exchange not possible, got %v", err)
	}
	var invalid *rules.InvalidMove
	if _, err := rules.ExchangeTiles(lang, rack, 10, []rules.TileInput{{Letter: "1"}}); !errors.As(err, &invalid) || invalid.Code != rules.CodeUnknownLetter {
		t.Fatalf("expected unknown letter, got %v", err)
	}
}
