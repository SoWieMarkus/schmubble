package engine

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type Processor struct {
	Board game.Board
	Trie  dictionary.Trie
}

type Result struct {
	Valid         bool
	Move          *game.Move
	AdjacentWords []game.Word
	Word          *game.Word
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
func (processor Processor) Process(tiles []game.Placement) (Result, error) {
	result := Result{
		Valid:         false,
		Move:          nil,
		AdjacentWords: []game.Word{},
		Word:          nil,
	}

	// Validates:
	// - tiles are placed in a row or column
	// - amount of tiles is within the allowed range
	// - no duplicate placements
	// Does NOT validate if the move can be played on the current board
	move, err := game.NewMove(tiles)
	if err != nil {
		return result, err
	}

	result.Move = move

	// TODO check that it touches existing tiles (if not the first move)
	// TODO check that if blocked cells are used
	// TODO check direction if only one tile is placed

	result.AdjacentWords = processor.Board.GetAdjacentWords(*move)

	word := processor.Board.GetWord(*move)
	result.Word = &word

	// Check if all words are valid
	for _, w := range result.AdjacentWords {
		if !processor.Trie.HasWord(w.String()) {
			return result, fmt.Errorf("invalid word formed: %s", w.String())
		}
	}

	// Check main word
	if !processor.Trie.HasWord(word.String()) {
		return result, fmt.Errorf("invalid main word formed: %s", word.String())
	}

	result.Valid = true
	return result, nil
}

// Commit a move to the board, updating its state
func (p Processor) Commit(result Result) error {
	if !result.Valid {
		return fmt.Errorf("cannot commit an invalid move")
	}
	move := result.Move
	if move == nil {
		return fmt.Errorf("cannot commit a nil move")
	}
	// Apply the move to the board
	return p.Board.ApplyMove(*move)
}
