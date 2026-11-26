package assist_test

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func rack(t *testing.T, letters string) tiles.Rack {
	t.Helper()
	r := tiles.Rack{}
	for _, l := range letters {
		if l == '?' {
			r = append(r, tiles.Joker())
			continue
		}
		r = append(r, tiles.NewTile(l, 1))
	}
	return r
}

func TestEvaluate(t *testing.T) {
	t.Parallel()
	lang, err := languages.GetLanguage(language.EN)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		rack    string
		hasMove bool
	}{
		{"word on the empty board", "CATSXQZ", true},
		{"no word with these letters", "QQQQQQQ", false},
		{"a joker makes a word", "QQQQQQ?", true},
		{"empty rack", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, err := board.Default()
			if err != nil {
				t.Fatal(err)
			}
			r := rack(t, tt.rack)
			got := assist.Evaluate(b, r, lang)
			if got.HasMove != tt.hasMove {
				t.Fatalf("HasMove = %v, want %v", got.HasMove, tt.hasMove)
			}
			if !got.HasMove {
				if got.BestScore != 0 {
					t.Fatalf("BestScore = %d without a move", got.BestScore)
				}
				return
			}
			moves := solver.NewSolver(b, lang).Solve(r)
			solver.SortBestFirst(moves)
			if got.BestScore != moves[0].Score || got.BestScore <= 0 {
				t.Fatalf("BestScore = %d, want %d", got.BestScore, moves[0].Score)
			}
		})
	}
}

func TestOptionsAny(t *testing.T) {
	t.Parallel()
	if (assist.Options{}).Any() {
		t.Fatal("no assist is on")
	}
	if !(assist.Options{NoMove: true}).Any() || !(assist.Options{MoveRating: true}).Any() {
		t.Fatal("one assist is on")
	}
}
