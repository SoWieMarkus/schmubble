package bot

import (
	"math/rand/v2"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func TestPickRanges(t *testing.T) {
	t.Parallel()
	rng := rand.New(rand.NewPCG(1, 1))
	for range 200 {
		if i := pick(Hard, 100, rng); i != 0 {
			t.Fatalf("hard must play the best move, got %d", i)
		}
		if i := pick(Medium, 100, rng); i < 15 || i >= 50 {
			t.Fatalf("medium out of range: %d", i)
		}
		if i := pick(Easy, 100, rng); i < 50 || i >= 100 {
			t.Fatalf("easy out of range: %d", i)
		}
		for _, level := range []Level{Easy, Medium, Hard} {
			if i := pick(level, 1, rng); i != 0 {
				t.Fatalf("%s with one move must take it, got %d", level, i)
			}
		}
	}
}

func TestFallback(t *testing.T) {
	t.Parallel()
	rack := tiles.Rack{tiles.NewTile('Q', 10), tiles.Joker(), tiles.NewTile('E', 1), tiles.NewTile('X', 8)}
	in := fallback(Turn{Rack: rack, BagCount: 3})
	if in.Type != schmubble.MoveTypeExchange || len(in.Exchange) != 2 || in.Exchange[0].Letter != "Q" || in.Exchange[1].Letter != "X" {
		t.Fatalf("expected to swap Q and X, got %+v", in)
	}
	if in := fallback(Turn{Rack: rack, BagCount: 1}); in.Type != schmubble.MoveTypePass {
		t.Fatalf("expected a pass with an almost empty bag, got %+v", in)
	}
}
