// Package bot plays the turns of computer players. The solver of pkg/solver
// finds every legal placement, the level decides which one the bot takes.
package bot

import (
	"cmp"
	"math/rand/v2"
	"slices"

	"github.com/SoWieMarkus/schmubble/new/internal/game"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Decide chooses the move of a bot.
//
//   - hard plays the best move.
//   - medium picks one of the good moves, from the top 15 % to 50 %.
//   - easy picks one of the weaker half.
//
// Without any legal placement the bot swaps its most valuable tiles, or
// passes when the bag is too small for that.
func Decide(turn *game.BotTurn, rng *rand.Rand) game.MoveInput {
	results := solver.NewSolver(turn.Board, turn.Language).Solve(turn.Rack)
	if len(results) == 0 {
		return fallback(turn)
	}
	slices.SortStableFunc(results, func(a, b solver.SolverResult) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.String(), b.String()))
	})
	return place(results[pick(turn.Level, len(results), rng)])
}

// pick returns the index of the chosen move in a list sorted best first.
func pick(level game.BotLevel, n int, rng *rand.Rand) int {
	lo, hi := 0, 1
	switch level {
	case game.BotEasy:
		lo, hi = n/2, n
	case game.BotMedium:
		lo, hi = n*15/100, n/2
	}
	if hi <= lo {
		hi = lo + 1
	}
	return min(lo+rng.IntN(hi-lo), n-1)
}

func place(r solver.SolverResult) game.MoveInput {
	input := game.MoveInput{Type: schmubble.MoveTypePlace}
	for _, p := range r.Placements {
		input.Placements = append(input.Placements, game.PlacementInput{
			Row:     p.Coordinate.Row,
			Column:  p.Coordinate.Column,
			Letter:  string(p.Tile.Letter),
			IsJoker: p.Tile.IsJoker,
		})
	}
	return input
}

// fallback swaps the most valuable tiles (jokers are kept) or passes.
func fallback(turn *game.BotTurn) game.MoveInput {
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
		return game.MoveInput{Type: schmubble.MoveTypePass}
	}
	slices.SortStableFunc(candidates, func(a, b tiles.Tile) int { return cmp.Compare(b.Score, a.Score) })
	input := game.MoveInput{Type: schmubble.MoveTypeExchange}
	for _, t := range candidates[:n] {
		input.Exchange = append(input.Exchange, game.TileInput{Letter: string(t.Letter)})
	}
	return input
}

// pass is the move of last resort when a chosen move turns out invalid.
func pass() game.MoveInput {
	return game.MoveInput{Type: schmubble.MoveTypePass}
}
