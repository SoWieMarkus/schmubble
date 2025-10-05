package common

import "fmt"

type SubMove struct {
	// Row where the tile will be placed
	Row int
	// Column where the tile will be placed
	Column int
	// The tile that will be placed
	Tile Tile
}

type Move struct {
	// All tiles and positions that will be placed with this move
	SubMoves []SubMove
}

// Check that the move is valid. This checks:
// - Are all sub moves in the same column or row
// - No coordinate appears twice
// - At least one tile is placed
// We don't need to check if the positions are adjacent, since we can extend existing words.
// We also don't check if the coordinates are legit, since this can only be tested with the corresponding board.
// To check if a move can be performed on a board, use SchmubbeBoard.Validate(move)
func (m Move) Validate() bool {
	// You need to place at least one tile
	if len(m.SubMoves) == 0 {
		return false
	}

	// Track coordinates to check for duplicates
	coordinates := make(map[string]bool)

	for _, subMove := range m.SubMoves {
		currentRow := subMove.Row
		currentColumn := subMove.Column

		// Check if coordinate is already used
		coordKey := fmt.Sprintf("%d,%d", currentRow, currentColumn)
		if coordinates[coordKey] {
			return false // Duplicate coordinate found
		}
		coordinates[coordKey] = true

		// Check if all moves are in the same row or column
		if currentRow != m.SubMoves[0].Row && currentColumn != m.SubMoves[0].Column {
			return false // Not in the same row or column
		}
	}

	return true
}
