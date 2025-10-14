package solver

import (
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type Solver struct {
	Board game.Board
	Trie  dictionary.Trie
}

type SolveResult struct {
	Placements []game.TilePlacement
	Score      int
}

func (solver Solver) Solve(Rack []game.Tile) ([]SolveResult, error) {
	// TODO Implement the solver logic

	// To do find patterns

	// To do fill patterns

	// check validity of patterns

	// calculate scores of patterns

	return []SolveResult{
		{
			Placements: []game.TilePlacement{
				{
					Coordinate: game.Coordinate{Row: 7, Column: 4},
					Tile:       game.Tile{Letter: 'H', Score: 4},
				},
			},
		},
	}, nil
}
