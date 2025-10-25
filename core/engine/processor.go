package engine

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Result struct {
	Valid          bool
	TilePlacements []board.TilePlacement
	AdjacentWords  []board.Word
	Word           *board.Word
	Error          error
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
func Process(board *board.Board, language dictionary.Language, tiles []board.TilePlacement) Result {
	validator := NewValidator(board)

	if err := validator.ValidateCellsExistAndAreEmpty(tiles); err != nil {
		return Result{Valid: false, Error: err}
	}

	if err := validator.ValidateNoDuplicates(tiles); err != nil {
		return Result{Valid: false, Error: err}
	}

	axis, err := validator.ValidateAxis(tiles)
	if err != nil {
		return Result{Valid: false, Error: fmt.Errorf("invalid axis: %w", err)}
	}

	extractor := NewExtractor(board)

	mainWord, err := extractor.ExtractMainWord(tiles, *axis)
	if err != nil {
		return Result{Valid: false, Error: fmt.Errorf("failed to extract main word: %w", err)}
	}
	if !language.HasWord(mainWord.String()) {
		return Result{Valid: false, Error: fmt.Errorf("invalid main word formed: %s", mainWord.String())}
	}

	adjacentWords, err := extractor.ExtractAdjacentWords(tiles)
	if err != nil {
		return Result{Valid: false, Error: fmt.Errorf("failed to extract adjacent words: %w", err)}
	}

	for _, w := range adjacentWords {
		if !language.HasWord(w.String()) {
			return Result{Valid: false, Error: fmt.Errorf("invalid word formed: %s", w.String())}
		}
	}

	return Result{
		Valid:          true,
		TilePlacements: tiles,
		AdjacentWords:  adjacentWords,
		Word:           mainWord,
		Error:          nil,
	}
}
