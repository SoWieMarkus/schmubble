package engine

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Processor struct {
	Board board.Board
	Trie  dictionary.Trie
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
func (processor Processor) Process(tiles []board.TilePlacement) (Result, error) {
	result := Result{
		Valid:          false,
		TilePlacements: nil,
		AdjacentWords:  []board.Word{},
		Word:           nil,
	}

	// TODO Validates:
	// - tiles are placed in a row or column
	// - amount of tiles is within the allowed range
	// - no duplicate placements

	// TODO check that it touches existing tiles (if not the first move)
	// TODO check that if blocked cells are used
	// TODO check direction if only one tile is placed
	// TODO get adjacent words
	// TODO get word

	// Check if all words are valid
	for _, w := range result.AdjacentWords {
		if !processor.Trie.HasWord(w.String()) {
			return result, fmt.Errorf("invalid word formed: %s", w.String())
		}
	}

	// Check main word
	if !processor.Trie.HasWord(result.Word.String()) {
		return result, fmt.Errorf("invalid main word formed: %s", result.Word.String())
	}

	result.Valid = true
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
