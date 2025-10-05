package common

import (
	"fmt"
	"sort"
)

type Word struct {
	Cells []Cell
}

// Create a new word from a slice of cells
// - The cells must be in a straight line (either same row or same column) and contain at least two cells
// - There can be no gaps between the cells
// - All cells must contain a tile
// - If the order of is not correct (i.e. left to right or top to bottom), the order will be corrected
func NewWord(originalCells []Cell) (*Word, error) {
	// Check if the word contains at least two cells
	if len(originalCells) < 2 {
		return nil, fmt.Errorf("A word must contain at least two cells")
	}

	// Copy the cells to avoid modifying the original slice
	cells := make([]Cell, len(originalCells))
	for i, cell := range originalCells {
		copiedCell := cell.DeepCopy()
		cells[i] = copiedCell
	}

	// Check if all cells are in a straight line (either same row or same column)
	sameRow := true
	sameColumn := true

	for _, cell := range cells {
		// Check if all cells contain a tile
		if cell.Tile == nil {
			return nil, fmt.Errorf("All cells in the word must contain a tile")
		}

		if cell.Row != cells[0].Row {
			sameRow = false
		}
		if cell.Column != cells[0].Column {
			sameColumn = false
		}
	}

	if !sameRow && !sameColumn {
		return nil, fmt.Errorf("All cells must be in a straight line")
	}

	if sameRow && sameColumn {
		return nil, fmt.Errorf("All cells cannot be in the same position")
	}

	// Correct the order of the cells if necessary and check for gaps
	if sameRow {
		sort.Slice(cells, func(i, j int) bool {
			return cells[i].Column < cells[j].Column
		})
		// Check for gaps in the row
		for i := 1; i < len(cells); i++ {
			currentCell := cells[i]
			previousCell := cells[i-1]

			if currentCell.Column != previousCell.Column+1 || currentCell.Row != previousCell.Row {
				return nil, fmt.Errorf("There are gaps between the cells in the word")
			}
		}
	}
	if sameColumn {
		sort.Slice(cells, func(i, j int) bool {
			return cells[i].Row < cells[j].Row
		})
		// Check for gaps in the column
		for i := 1; i < len(cells); i++ {
			currentCell := cells[i]
			previousCell := cells[i-1]

			if currentCell.Row != previousCell.Row+1 || currentCell.Column != previousCell.Column {
				return nil, fmt.Errorf("There are gaps between the cells in the word")
			}
		}
	}
	return &Word{Cells: cells}, nil
}

// Get the string representation of the word (the letters formed by the tiles in the cells)
func (w Word) String() string {
	result := ""
	for _, cell := range w.Cells {
		tile := cell.Tile
		if tile == nil {
			panic("Illegal state: Cell in Word has no Tile")
		}
		result += string(tile.Letter)
	}
	return result
}

// Calculate the score of the word, taking into account tile scores and cell effects
func (w Word) GetScore() int {
	score := 0
	totalMultiplier := 1

	for _, cell := range w.Cells {
		if cell.Tile == nil {
			panic("Illegal state: Cell in Word has no Tile")
		}
		characterMultiplier := 1
		wordMultiplier := 1
		if cell.Effect != nil {
			characterMultiplier = cell.Effect.CharacterMultiplier
			wordMultiplier = cell.Effect.WordMultiplier
		}

		tileScore := cell.Tile.Score * characterMultiplier

		score += tileScore
		totalMultiplier *= wordMultiplier
	}
	return score * totalMultiplier
}
