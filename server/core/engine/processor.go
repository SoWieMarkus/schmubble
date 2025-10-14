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
	if result.Valid == false {
		return fmt.Errorf("cannot commit an invalid move")
	}
	move := result.Move
	if move == nil {
		return fmt.Errorf("cannot commit a nil move")
	}
	// Apply the move to the board
	return p.Board.ApplyMove(*move)
}

/*
// Check if a move is valid for the current state of the board
func (board SchmubbleBoard) Validate(move Move) bool {
	// Check if at least one tile is placed
	// Here check again if they are all in the same row or column
	// This is redundant but ensures that the Move struct is always valid
	// Check if all cells are existing and not locked! Empty cells are overridden
	// Check no gaps in the move
	// Check all words formed are valid (requires dictionary)
	// is adjacent to existing words
	return false
}

// Calculate the score for a given move
func (board SchmubbleBoard) GetScore(move Move) (int, error) {
	if !board.Validate(move) {
		return 0, fmt.Errorf("Invalid move")
	}

	words, err := board.GetAdjacentWords(move)
	if len(words) == 0 || err != nil {
		return 0, fmt.Errorf("Error getting words for move: %v (amount %d)", err, len(words))
	}

	word, err := board.GetWord(move)
	if err != nil {
		return 0, fmt.Errorf("Error getting word for move: %v", err)
	}

	score := word.GetScore()
	for _, word := range words {
		score += word.GetScore()
	}

	return score, nil
}

// Apply a move to the board, updating the state accordingly
func (board SchmubbleBoard) ApplyMove(move Move) error {
	// First check the move is valid
	if !board.Validate(move) {
		return fmt.Errorf("Invalid move")
	}
	return nil
}

// TODO REFACTOR ME
// Get all new words formed by the move
func (board SchmubbleBoard) GetAdjacentWords(move Move) ([]Word, error) {
	if board.Validate(move) == false {
		return nil, fmt.Errorf("Invalid move")
	}

	words := []Word{}
	orthogonalAxis := move.Axis.Orthogonal()

	for _, subMove := range move.SubMoves {
		// If there is not adjacent tile in either direction, skip this submove
		if !board.hasAdjacentTileInDirection(subMove.Coordinate, orthogonalAxis.Forward) && !board.hasAdjacentTileInDirection(subMove.Coordinate, orthogonalAxis.Backward) {
			continue
		}
		cells := []Cell{}

		currentCoordinate := subMove.Coordinate

		// Move backwards to find the start of the word
		for {
			previousCoordinate := currentCoordinate.Move(orthogonalAxis.Backward)
			previousCell, err := board.GetCell(previousCoordinate)
			if err != nil || previousCell.IsEmpty() {
				break
			}
			// Add to the beginning of the slice
			// Deep copy the cell to avoid modifying the board state
			cells = append([]Cell{previousCell.DeepCopy()}, cells...)
			currentCoordinate = previousCoordinate
		}

		// Add the submove cell
		subMoveCell, err := board.GetCell(subMove.Coordinate)
		if err != nil {
			// This should not happen since we validated the move
			return nil, fmt.Errorf("Error getting cell for sub move at (%d, %d): %v", subMove.Coordinate.Row, subMove.Coordinate.Column, err)
		}
		copiedSubMoveCell := subMoveCell.DeepCopy()
		copiedSubMoveCell.Tile = &subMove.Tile
		cells = append(cells, copiedSubMoveCell)

		currentCoordinate = subMove.Coordinate

		// Move forwards to find the end of the word
		for {
			nextCoordinate := currentCoordinate.Move(orthogonalAxis.Forward)
			nextCell, err := board.GetCell(nextCoordinate)
			if err != nil || nextCell.IsEmpty() {
				break
			}
			// Add to the end of the slice
			// Deep copy the cell to avoid modifying the board state
			cells = append(cells, nextCell.DeepCopy())
			currentCoordinate = nextCoordinate
		}

		// Add word to list of words
		word, err := NewWord(cells)
		if err != nil {
			// This should not happen, since we checked for gaps and at least two cells
			return nil, fmt.Errorf("Error creating word from cells: %v", err)
		}
		words = append(words, *word)
	}
	return words, nil
}

// Get the main word formed by the move
func (board SchmubbleBoard) GetWord(move Move) (*Word, error) {
	// TODO validate move?
	return nil, nil
}*/
