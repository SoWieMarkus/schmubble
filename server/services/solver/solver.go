package solver

import (
	"github.com/SoWieMarkus/schmubble/core/game/board"
	"github.com/SoWieMarkus/schmubble/core/game/dictionary"
)

type Solver struct {
	Board board.Board
	Trie  dictionary.Trie
}

type SolveResult struct {
	Placements []board.TilePlacement
	Score      int
}

func (solver Solver) Solve(Rack []board.Tile) ([]SolveResult, error) {
	// TODO Implement the solver logic

	// To do find patterns

	// To do fill patterns

	// check validity of patterns

	// calculate scores of patterns

	return []SolveResult{
		{
			Placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 7, Column: 4},
					Tile:       board.Tile{Letter: 'H', Score: 4},
				},
			},
		},
	}, nil
}
