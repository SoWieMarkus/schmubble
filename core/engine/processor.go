package engine

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Processor struct {
	Board    board.Board
	Language dictionary.Language
}

type Result struct {
	Valid          bool
	TilePlacements []board.TilePlacement
	AdjacentWords  []board.Word
	Word           *board.Word
}

func (result Result) Score() int {
	if !result.Valid {
		return 0
	}
	score := result.Word.GetScore()
	for _, w := range result.AdjacentWords {
		score += w.GetScore()
	}
	return score
}

// Process a move and return the result
func (processor Processor) Process(tiles []board.TilePlacement) (*Result, error) {
	validator := NewValidator(&processor.Board)

	if err := validator.ValidateCellsExistAndAreEmpty(tiles); err != nil {
		return nil, fmt.Errorf("one or more placements are on invalid or already taken positions: %w", err)
	}

	if err := validator.ValidateNoDuplicates(tiles); err != nil {
		return nil, fmt.Errorf("duplicate placements found: %w", err)
	}

	axis, err := validator.ValidateAxis(tiles)
	if err != nil {
		return nil, fmt.Errorf("invalid axis: %w", err)
	}

	extractor := NewExtractor(&processor.Board)

	mainWord, err := extractor.ExtractMainWord(tiles, *axis)
	if err != nil {
		return nil, fmt.Errorf("failed to extract main word: %w", err)
	}
	if processor.Language.HasWord(mainWord.String()) {
		return nil, fmt.Errorf("invalid main word formed: %s", mainWord.String())
	}

	adjacentWords, err := extractor.ExtractAdjacentWords(tiles)
	if err != nil {
		return nil, fmt.Errorf("failed to extract adjacent words: %w", err)
	}

	for _, w := range adjacentWords {
		if !processor.Language.HasWord(w.String()) {
			return nil, fmt.Errorf("invalid word formed: %s", w.String())
		}
	}

	result := &Result{
		Valid:          true,
		TilePlacements: tiles,
		AdjacentWords:  adjacentWords,
		Word:           mainWord,
	}

	return result, nil
}

// Commit a move to the board, updating its state
func (p Processor) Commit(result Result) error {
	if !result.Valid {
		return fmt.Errorf("cannot commit an invalid move")
	}
	tilesToPlace := result.TilePlacements
	if tilesToPlace == nil {
		return fmt.Errorf("cannot commit a nil move")
	}
	// Apply the move to the board
	return p.Board.SetTile(tilesToPlace...)
}
