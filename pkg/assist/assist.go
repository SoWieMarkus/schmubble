// Package assist computes the help a game can give its players when the
// creator turned it on: how a move compares to the best one possible and
// whether any word can be placed at all.
//
// It holds no state and does no I/O, so the server and the mobile core give
// exactly the same help.
package assist

import (
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Options are the assists of a game. They hold for every player.
type Options struct {
	// Rate the move being built against the best possible move.
	MoveRating bool `json:"moveRating"`
	// Tell the player when no word can be placed.
	NoMove bool `json:"noMove"`
}

// Any reports whether at least one assist is on.
func (o Options) Any() bool { return o.MoveRating || o.NoMove }

// Result is the help for one position.
type Result struct {
	// Whether at least one word can be placed. Exchanging or passing is
	// possible either way.
	HasMove bool
	// Score of the best placement, 0 without one.
	BestScore int
}

// Evaluate solves the position of rack on b.
func Evaluate(b *board.Board, rack tiles.Rack, lang *language.Language) Result {
	r := Result{}
	for _, m := range solver.NewSolver(b, lang).Solve(rack) {
		r.HasMove = true
		r.BestScore = max(r.BestScore, m.Score)
	}
	return r
}
