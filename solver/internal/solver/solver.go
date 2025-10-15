package solver

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Solver struct {
	Board    board.Board
	Language dictionary.Language
}

type SolveResult struct {
	Placements []board.TilePlacement
	Score      int
}

func NewSolver(board board.Board, languageCode dictionary.LanguageCode) (*Solver, error) {
	language, exists := dictionary.Languages[languageCode]
	if !exists {
		return nil, fmt.Errorf("language with code %s not found", languageCode)
	}

	return &Solver{
		Board:    board,
		Language: language,
	}, nil
}

func (solver *Solver) Solve(Rack []board.Tile) ([]SolveResult, error) {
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
