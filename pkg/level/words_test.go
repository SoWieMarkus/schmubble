package level

import (
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func TestWords(t *testing.T) {
	b, err := board.Preset(board.Presets()[0])
	if err != nil {
		t.Fatal(err)
	}
	at := func(row, column int, letter rune) board.TilePlacement {
		return board.TilePlacement{Coordinate: board.Coordinate{Row: row, Column: column}, Tile: tiles.NewTile(letter, 1)}
	}
	// HUT across, HAUS down from its H.
	if err := b.SetTile(at(3, 3, 'H'), at(3, 4, 'U'), at(3, 5, 'T'), at(4, 3, 'A'), at(5, 3, 'U'), at(6, 3, 'S')); err != nil {
		t.Fatal(err)
	}
	if got := Words(b, nil); !slices.Equal(got, []string{"HUT", "HAUS"}) {
		t.Errorf("board words: got %v", got)
	}
	// An E below the U of HUT forms UE down and touches nothing else.
	if got := Words(b, []board.TilePlacement{at(4, 4, 'E')}); !slices.Equal(got, []string{"AE", "UE"}) {
		t.Errorf("move words: got %v", got)
	}
}

func TestBlocklist(t *testing.T) {
	list := ParseBlocklist("# comment\n\nmord\n^RAPE\n=CUM\n")
	for word, want := range map[string]bool{
		"ERMORDET": true, "Mord": true, "MOND": false,
		"RAPED": true, "GRAPE": false,
		"CUM": true, "CUMULUS": false,
	} {
		if _, got := list.Blocked(word); got != want {
			t.Errorf("%s: blocked %v, want %v", word, got, want)
		}
	}
}
