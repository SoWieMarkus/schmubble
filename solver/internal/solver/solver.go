package solver

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type Solver struct {
	Board    board.Board
	Language dictionary.Language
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

func Solve(board *board.Board, languageCode dictionary.LanguageCode, rack game.Rack) ([]ProcessingResult, error) {
	patterns := CalculatePatterns(board, len(rack))

	results := []ProcessingResult{}
	for _, pattern := range patterns {
		patternResults := ProcessPattern(board, pattern, rack)
		results = append(results, patternResults...)
	}

	return results, nil
}
