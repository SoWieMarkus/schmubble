package game

import (
	"reflect"
	"testing"
)

func TestWord_NewWord(t *testing.T) {
	tests := []struct {
		Name      string
		Cells     []Cell
		ExpectErr bool
	}{
		{
			Name: "Valid horizontal word",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			ExpectErr: false,
		},
		{
			Name: "Valid vertical word",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'W', Score: 4}},
				{Coordinate: Coordinate{Row: 1, Column: 0}, Tile: &Tile{Letter: 'O', Score: 1}},
				{Coordinate: Coordinate{Row: 2, Column: 0}, Tile: &Tile{Letter: 'R', Score: 1}},
				{Coordinate: Coordinate{Row: 3, Column: 0}, Tile: &Tile{Letter: 'D', Score: 2}},
			},
			ExpectErr: false,
		},
		{
			Name: "Invalid word - not in a straight line",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'T', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 1, Column: 1}, Tile: &Tile{Letter: 'S', Score: 1}},
			},
			ExpectErr: true,
		},
		{
			Name: "Invalid word - gaps in horizontal",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'G', Score: 2}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'A', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'P', Score: 3}},
			},
			ExpectErr: true,
		},
		{
			Name: "Invalid word - single cell",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'A', Score: 1}},
			},
			ExpectErr: true,
		},
		{
			Name:      "Invalid word - empty cell list",
			Cells:     []Cell{},
			ExpectErr: true,
		},
		{
			Name: "Invalid word - cell without tile",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'N', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: nil},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'T', Score: 1}},
			},
			ExpectErr: true,
		},
		{
			Name: "Valid horizontal word - unordered cells",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
			},
			ExpectErr: false,
		},
		{
			Name: "Valid vertical word - unordered cells",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 3, Column: 0}, Tile: &Tile{Letter: 'D', Score: 2}},
				{Coordinate: Coordinate{Row: 1, Column: 0}, Tile: &Tile{Letter: 'O', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'W', Score: 4}},
				{Coordinate: Coordinate{Row: 2, Column: 0}, Tile: &Tile{Letter: 'R', Score: 1}},
			},
			ExpectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			word, err := NewWord(tt.Cells)
			if (err != nil) != tt.ExpectErr {
				t.Errorf("NewWord() error = %v, expectErr %v", err, tt.ExpectErr)
				return
			}
			if err == nil && word == nil {
				t.Errorf("NewWord() = nil word with no error")
			}
			if err != nil && word != nil {
				t.Errorf("NewWord() = non-nil word with error: %v", err)
			}

			if tt.ExpectErr {
				return
			}

			for i := 1; i < len(word.Cells); i++ {
				currentCell := word.Cells[i]
				previousCell := word.Cells[i-1]

				deltaColumn := currentCell.Coordinate.Column - previousCell.Coordinate.Column
				deltaRow := currentCell.Coordinate.Row - previousCell.Coordinate.Row

				if !((deltaColumn == 1 && deltaRow == 0) || (deltaColumn == 0 && deltaRow == 1)) {
					t.Errorf("Cells are not in the correct order or have gaps: %v followed by %v", previousCell.Coordinate, currentCell.Coordinate)
				}
			}

		})
	}
}

func TestWord_String(t *testing.T) {
	tests := []struct {
		Name  string
		Cells []Cell
		Want  string
	}{
		{
			Name: "Horizontal word",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			Want: "HELLO",
		},
		{
			Name: "Vertical word",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'W', Score: 4}},
				{Coordinate: Coordinate{Row: 1, Column: 0}, Tile: &Tile{Letter: 'O', Score: 1}},
				{Coordinate: Coordinate{Row: 2, Column: 0}, Tile: &Tile{Letter: 'R', Score: 1}},
				{Coordinate: Coordinate{Row: 3, Column: 0}, Tile: &Tile{Letter: 'D', Score: 2}},
			},
			Want: "WORD",
		},
		{
			Name: "Unordered word",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'W', Score: 4}},
				{Coordinate: Coordinate{Row: 2, Column: 0}, Tile: &Tile{Letter: 'R', Score: 1}},
				{Coordinate: Coordinate{Row: 3, Column: 0}, Tile: &Tile{Letter: 'D', Score: 2}},
				{Coordinate: Coordinate{Row: 1, Column: 0}, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			Want: "WORD",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			word, err := NewWord(tt.Cells)
			if err != nil {
				t.Fatalf("NewWord() error = %v", err)
			}
			got := word.String()
			if got != tt.Want {
				t.Errorf("Word.String() = %v; want %v", got, tt.Want)
			}
		})
	}
}

func TestWord_GetScore(t *testing.T) {

	doubleLetterEffect := DoubleLetterEffect()
	doubleWordEffect := DoubleWordEffect()
	tests := []struct {
		Name      string
		Cells     []Cell
		WantScore int
	}{
		{
			Name: "Simple horizontal word",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			WantScore: 8,
		},
		{
			Name: "Word with double letter effect",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			WantScore: 12, // H=8 + E=1 + L=1 + L=1 + O=1 = 12
		},
		{
			Name: "Word with double word effect",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect},
			},
			WantScore: 16, // (H=4 + E=1 + L=1 + L=1 + O=1) * 2 = 16
		},
		{
			Name: "Word with multiple effects",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect},
			},
			WantScore: 24, // (H=8 + E=1 + L=1 + L=1 + O=1) * 2 = 24
		},
		{
			Name: "Word with multiple word multiplier effects",
			Cells: []Cell{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}},
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}, Effect: &doubleWordEffect},
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect},
			},
			WantScore: 48, // (H=8 + E=1 + L=1 + L=1 + O=1) * 2 * 2 = 48
		},
		{
			Name: "Word with locked cells",
			Cells: []Cell{
				// Ignore effect because the cell is locked
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect, IsLocked: true},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'E', Score: 1}, IsLocked: true},
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: &Tile{Letter: 'L', Score: 1}, IsLocked: true},
				// Apply effect because the cell is not locked
				{Coordinate: Coordinate{Row: 0, Column: 3}, Tile: &Tile{Letter: 'L', Score: 1}, Effect: &doubleWordEffect, IsLocked: false},
				// Ignore effect because the cell is locked
				{Coordinate: Coordinate{Row: 0, Column: 4}, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect, IsLocked: true},
			},
			WantScore: 16, // (H=4 + E=1 + L=1 + L=1 + O=1) * 2 = 16
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			word, err := NewWord(tt.Cells)
			if err != nil {
				t.Fatalf("NewWord() error = %v", err)
			}
			gotScore := word.GetScore()
			if gotScore != tt.WantScore {
				t.Errorf("Word.GetScore() = %v; want %v", gotScore, tt.WantScore)
			}
		})
	}
}

func TestHelper_deepCopyCells(t *testing.T) {
	originalCells := []Cell{
		{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: &Tile{Letter: 'A', Score: 1}, Effect: nil},
		{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: &Tile{Letter: 'B', Score: 3}, Effect: nil},
	}

	copiedCells := deepCopyCells(originalCells)

	if !reflect.DeepEqual(originalCells, copiedCells) {
		t.Errorf("deepCopyCells() = %v; want %v", copiedCells, originalCells)
	}

	// Modify the copied cells
	copiedCells[0].Tile.Letter = 'Z'
	copiedCells[1].Effect = &Effect{CharacterMultiplier: 2, WordMultiplier: 1}

	// Ensure the original cells are unchanged
	if reflect.DeepEqual(originalCells, copiedCells) {
		t.Errorf("Modifying the copied cells affected the original cells")
	}
}
