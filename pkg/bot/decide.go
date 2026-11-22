// Package bot decides the moves of computer players. The solver of pkg/solver
// finds every legal placement, the level decides which one the bot takes.
//
// It holds no state and does no I/O, so the server and the mobile core play
// with exactly the same strategy.
package bot

import (
	"cmp"
	"math/rand/v2"
	"slices"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Level is the strength of a bot.
type Level string

const (
	Easy   Level = "easy"
	Medium Level = "medium"
	Hard   Level = "hard"
)

// Turn is everything a bot needs to choose its move.
type Turn struct {
	Level Level
	// The board with every tile placed so far.
	Board    *board.Board
	Rack     tiles.Rack
	Language *language.Language
	// Number of tiles left in the bag.
	BagCount int
}

// Decide chooses the move of a bot.
//
//   - hard plays the best move.
//   - medium picks one of the good moves, from the top 15 % to 50 %.
//   - easy picks one of the weaker half.
//
// Without any legal placement the bot swaps its most valuable tiles, or
// passes when the bag is too small for that.
func Decide(turn Turn, rng *rand.Rand) rules.MoveInput {
	results := solver.NewSolver(turn.Board, turn.Language).Solve(turn.Rack)
	if len(results) == 0 {
		return fallback(turn)
	}
	slices.SortStableFunc(results, func(a, b solver.SolverResult) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.String(), b.String()))
	})
	return place(results[pick(turn.Level, len(results), rng)])
}

// Pass is the move of last resort, for example when a chosen move turns out
// invalid.
func Pass() rules.MoveInput {
	return rules.MoveInput{Type: schmubble.MoveTypePass}
}

// pick returns the index of the chosen move in a list sorted best first.
func pick(level Level, n int, rng *rand.Rand) int {
	lo, hi := 0, 1
	switch level {
	case Easy:
		lo, hi = n/2, n
	case Medium:
		lo, hi = n*15/100, n/2
	}
	if hi <= lo {
		hi = lo + 1
	}
	return min(lo+rng.IntN(hi-lo), n-1)
}

func place(r solver.SolverResult) rules.MoveInput {
	input := rules.MoveInput{Type: schmubble.MoveTypePlace}
	for _, p := range r.Placements {
		input.Placements = append(input.Placements, rules.PlacementInput{
			Row:     p.Coordinate.Row,
			Column:  p.Coordinate.Column,
			Letter:  string(p.Tile.Letter),
			IsJoker: p.Tile.IsJoker,
		})
	}
	return input
}

// fallback swaps the most valuable tiles (jokers are kept) or passes.
func fallback(turn Turn) rules.MoveInput {
	// The engine needs more tiles in the bag than are exchanged.
	n := min(len(turn.Rack), turn.BagCount-1)
	candidates := []tiles.Tile{}
	for _, t := range turn.Rack {
		if !t.IsJoker {
			candidates = append(candidates, t)
		}
	}
	n = min(n, len(candidates))
	if n <= 0 {
		return Pass()
	}
	slices.SortStableFunc(candidates, func(a, b tiles.Tile) int { return cmp.Compare(b.Score, a.Score) })
	input := rules.MoveInput{Type: schmubble.MoveTypeExchange}
	for _, t := range candidates[:n] {
		input.Exchange = append(input.Exchange, rules.TileInput{Letter: string(t.Letter)})
	}
	return input
}
