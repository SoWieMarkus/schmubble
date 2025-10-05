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
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			WantScore: 8,
		},
		{
			Name: "Word with double letter effect",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}},
			},
			WantScore: 12, // H=8 + E=1 + L=1 + L=1 + O=1 = 12
		},
		{
			Name: "Word with double word effect",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect},
			},
			WantScore: 16, // (H=4 + E=1 + L=1 + L=1 + O=1) * 2 = 16
		},
		{
			Name: "Word with multiple effects",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect},
			},
			WantScore: 24, // (H=8 + E=1 + L=1 + L=1 + O=1) * 2 = 24
		},
		{
			Name: "Word with multiple word multiplier effects",
			Cells: []Cell{
				{Row: 0, Column: 0, Tile: &Tile{Letter: 'H', Score: 4}, Effect: &doubleLetterEffect},
				{Row: 0, Column: 1, Tile: &Tile{Letter: 'E', Score: 1}},
				{Row: 0, Column: 2, Tile: &Tile{Letter: 'L', Score: 1}},
				{Row: 0, Column: 3, Tile: &Tile{Letter: 'L', Score: 1}, Effect: &doubleWordEffect},
				{Row: 0, Column: 4, Tile: &Tile{Letter: 'O', Score: 1}, Effect: &doubleWordEffect},
			},
			WantScore: 48, // (H=8 + E=1 + L=1 + L=1 + O=1) * 2 * 2 = 48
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
