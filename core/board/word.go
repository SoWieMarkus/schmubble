package board

import (
	"fmt"
	"sort"
)

// Represents a word formed by a sequence of cells on the board
type Word struct {
	Cells []Cell
	Axis  Axis
}

// Helper function to deep copy a slice of cells
func deepCopyCells(cells []Cell) []Cell {
	copiedCells := make([]Cell, len(cells))
	for i, cell := range cells {
		copiedCell := cell.DeepCopy()
		copiedCells[i] = copiedCell
	}
	return copiedCells
}

// Create a new word from a slice of cells
// - The cells must be in a straight line (either same row or same column) and contain at least two cells
// - There can be no gaps between the cells
// - All cells must contain a tile
// - If the order of is not correct (i.e. left to right or top to bottom), the order will be corrected
func NewWord(originalCells []Cell) (*Word, error) {
	// Check if the word contains at least two cells
	if len(originalCells) < 2 {
		return nil, fmt.Errorf("a word must contain at least two cells")
	}

	// Deep copy the cells to avoid modifying the original slice
	cells := deepCopyCells(originalCells)

	// Check if all cells are in a straight line (either same row or same column)
	sameRow := true
	sameColumn := true

	for _, cell := range cells {
		// Check if all cells contain a tile
		if cell.Tile == nil {
			return nil, fmt.Errorf("all cells in the word must contain a tile")
		}

		if cell.Coordinate.Row != cells[0].Coordinate.Row {
			sameRow = false
		}
		if cell.Coordinate.Column != cells[0].Coordinate.Column {
			sameColumn = false
		}
	}

	if !sameRow && !sameColumn {
		return nil, fmt.Errorf("all cells must be in a straight line")
	}

	if sameRow && sameColumn {
		return nil, fmt.Errorf("all cells cannot be in the same position")
	}

	var axis Axis

	// Correct the order of the cells if necessary and check for gaps
	if sameRow {
		sort.Slice(cells, func(i, j int) bool {
			return cells[i].Coordinate.Column < cells[j].Coordinate.Column
		})
		// Check for gaps in the row
		for i := 1; i < len(cells); i++ {
			currentCoordinate := cells[i].Coordinate
			previousCoordinate := cells[i-1].Coordinate

			if currentCoordinate.Column != previousCoordinate.Column+1 || currentCoordinate.Row != previousCoordinate.Row {
				return nil, fmt.Errorf("there are gaps between the cells in the word")
			}
		}
		axis = Horizontal()
	}
	if sameColumn {
		sort.Slice(cells, func(i, j int) bool {
			return cells[i].Coordinate.Row < cells[j].Coordinate.Row
		})
		// Check for gaps in the column
		for i := 1; i < len(cells); i++ {
			currentCoordinate := cells[i].Coordinate
			previousCoordinate := cells[i-1].Coordinate

			if currentCoordinate.Row != previousCoordinate.Row+1 || currentCoordinate.Column != previousCoordinate.Column {
				return nil, fmt.Errorf("there are gaps between the cells in the word")
			}
		}
		axis = Vertical()
	}
	return &Word{Cells: cells, Axis: axis}, nil
}

// Get the string representation of the word (the letters formed by the tiles in the cells)
func (w Word) String() string {
	result := ""
	for _, cell := range w.Cells {
		if cell.Tile == nil {
			panic("Illegal state: Cell in Word has no Tile")
		}
		result += string(cell.Tile.Letter)
	}
	return result
}

// Calculate the score of the word, taking into account tile scores and cell effects
func (w Word) GetScore() int {
	score := 0
	totalMultiplier := 1

	for _, cell := range w.Cells {
		// Get the multipliers from the cell effect, defaulting to 1 if no effect
		characterMultiplier := 1
		wordMultiplier := 1

		// Ignore effects on cells with tiles (because effect was used already)
		if cell.Effect != nil && cell.IsEmpty() {
			characterMultiplier = cell.Effect.CharacterMultiplier
			wordMultiplier = cell.Effect.WordMultiplier
		}

		// The letter multiplier is only applied to the tile
		tileScore := cell.Tile.Score * characterMultiplier

		score += tileScore
		totalMultiplier *= wordMultiplier
	}

	return score * totalMultiplier
}
