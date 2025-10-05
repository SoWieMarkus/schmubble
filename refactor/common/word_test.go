package common

import "testing"

func TestWord_NewWord(t *testing.T) {
	tests := []struct {
		Name      string
		Cells     []Cell
		ExpectErr bool
	}{
		{
			Name: "Valid horizontal word",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			ExpectErr: false,
		},
		{
			Name: "Valid vertical word",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'W', Score: 4}},
				{Row: 1, Column: 0, Tile: &Tile{Letter: 'O', Score: 1}},
				{Row: 2, Column: 0, Tile: &Tile{Letter: 'R', Score: 1}},
				{Row: 3, Column: 0, Tile: &Tile{Letter: 'D', Score: 2}},
			},
			ExpectErr: false,
		},
		{
			Name: "Invalid word - not in a straight line",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'T', Score: 1}},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 1, Column: 1, Tile: &Tile{Letter: 'S', Score: 1}},
			},
			ExpectErr: true,
		},
		{
			Name: "Invalid word - gaps in horizontal",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'G', Score: 2}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'A', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'P', Score: 3}},
			},
			ExpectErr: true,
		},
		{
			Name: "Invalid word - single cell",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'A', Score: 1}},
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
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'N', Score: 1}},
				{Row: 0, Column: 1, Tile: nil},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'T', Score: 1}},
			},
			ExpectErr: true,
		},
		{
			Name: "Valid horizontal word - unordered cells",
			Cells: []Cell{
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}},
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
			},
			ExpectErr: false,
		},
		{
			Name: "Valid vertical word - unordered cells",
			Cells: []Cell{
				{Row: 3, Column: 0, Tile: &Tile{Letter: 'D', Score: 2}},
				{Row: 1, Column: 0, Tile: &Tile{Letter: 'O', Score: 1}},
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'W', Score: 4}},
				{Row: 2, Column: 0, Tile: &Tile{Letter: 'R', Score: 1}},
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
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			Want: "HELLO",
		},
		{
			Name: "Vertical word",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'W', Score: 4}},
				{Row: 1, Column: 0, Tile: &Tile{Letter: 'O', Score: 1}},
				{Row: 2, Column: 0, Tile: &Tile{Letter: 'R', Score: 1}},
				{Row: 3, Column: 0, Tile: &Tile{Letter: 'D', Score: 2}},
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
