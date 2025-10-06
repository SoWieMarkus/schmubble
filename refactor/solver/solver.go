package solver

import (
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type Solver struct {
	Board game.Board
	Trie  dictionary.Trie
}

func (solver Solver) Solve(Rack []game.Tile) ([]game.Placement, error) {
	// TODO Implement the solver logic

	// To do find patterns

	// To do fill patterns

	// check validity of patterns

	// calculate scores of patterns

	return []game.Placement{}, nil
}
