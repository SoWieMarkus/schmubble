package board

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

//go:embed boards/test.board
var testBoard string

//go:embed boards/default.board
var defaultBoard string

func TestBoard_Default(t *testing.T) {
	board, err := Default()
	if err != nil {
		t.Fatalf("Default() returned an error: %v", err)
	}
	if board == nil {
		t.Fatalf("Default() returned nil board")
	}
}

// Every board file must parse, round trip and contain at least one start cell.
func TestBoard_Files(t *testing.T) {
	entries, err := os.ReadDir("boards")
	if err != nil {
		t.Fatalf("reading boards: %v", err)
	}
	for _, entry := range entries {
		t.Run(entry.Name(), func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("boards", entry.Name()))
			if err != nil {
				t.Fatalf("reading board: %v", err)
			}
			b, err := FromString(string(raw))
			if err != nil {
				t.Fatalf("FromString() returned an error: %v", err)
			}
			if got := b.Encode(); got != string(raw) {
				t.Errorf("Encode() does not round trip:\n%s\nwant:\n%s", got, raw)
			}
			starts := 0
			for row := 0; row < b.Height(); row++ {
				for col := 0; col < b.Width(); col++ {
					cell := b.GetCell(Coordinate{Row: row, Column: col})
					if cell != nil && cell.Effect != nil && cell.Effect.Type == EffectTypeStart {
						starts++
					}
				}
			}
			if starts == 0 {
				t.Errorf("board has no start cell")
			}
		})
	}
}

func TestBoard_FromString(t *testing.T) {
	tests := []struct {
		Name          string
		Board         string
		ExpectedBoard *Board
		ExpectError   bool
	}{
		{
			Name:  "Valid board string",
			Board: ".....\n.....\n.....\n.....\n....#",
			ExpectedBoard: &Board{
				cells: [][]*Cell{
					{NewCell(0, 0, nil), NewCell(0, 1, nil), NewCell(0, 2, nil), NewCell(0, 3, nil), NewCell(0, 4, nil)},
					{NewCell(1, 0, nil), NewCell(1, 1, nil), NewCell(1, 2, nil), NewCell(1, 3, nil), NewCell(1, 4, nil)},
					{NewCell(2, 0, nil), NewCell(2, 1, nil), NewCell(2, 2, nil), NewCell(2, 3, nil), NewCell(2, 4, nil)},
					{NewCell(3, 0, nil), NewCell(3, 1, nil), NewCell(3, 2, nil), NewCell(3, 3, nil), NewCell(3, 4, nil)},
					{NewCell(4, 0, nil), NewCell(4, 1, nil), NewCell(4, 2, nil), NewCell(4, 3, nil), nil},
				},
				height: 5,
				width:  5,
			},
			ExpectError: false,
		},
		{
			Name:          "Invalid board string with unknown effect code",
			Board:         ".....\n..i..\n.....\n.....\n.....",
			ExpectedBoard: nil,
			ExpectError:   true,
		},
		{
			Name:  "Irregular shapes",
			Board: ".\n..\n...\n....\n.....",
			ExpectedBoard: &Board{
				cells: [][]*Cell{
					{NewCell(0, 0, nil), nil, nil, nil, nil},
					{NewCell(1, 0, nil), NewCell(1, 1, nil), nil, nil, nil},
					{NewCell(2, 0, nil), NewCell(2, 1, nil), NewCell(2, 2, nil), nil, nil},
					{NewCell(3, 0, nil), NewCell(3, 1, nil), NewCell(3, 2, nil), NewCell(3, 3, nil), nil},
					{NewCell(4, 0, nil), NewCell(4, 1, nil), NewCell(4, 2, nil), NewCell(4, 3, nil), NewCell(4, 4, nil)},
				},
				height: 5,
				width:  5,
			},
			ExpectError: false,
		},
		{
			Name:          "Empty board string",
			Board:         "",
			ExpectedBoard: nil,
			ExpectError:   true,
		},
		{
			Name:          "Board with only newlines",
			Board:         "\n\n\n",
			ExpectedBoard: nil,
			ExpectError:   true,
		},
		{
			Name:          "Size too small (3 x 3)",
			Board:         "...\n...\n...",
			ExpectedBoard: nil,
			ExpectError:   true,
		},
		{
			Name:          "Size too big (31 x 5)",
			Board:         "...............................\n...\n...\n...\n...",
			ExpectedBoard: nil,
			ExpectError:   true,
		},
		{
			Name:  "Board with effects",
			Board: fmt.Sprintf("%c%c%c%c%c\n.....\n.....\n.....\n.....", EffectCodeDoubleLetter, EffectCodeTripleLetter, EffectCodeDoubleWord, EffectCodeTripleWord, EffectCodeStart),
			ExpectedBoard: &Board{
				cells: [][]*Cell{
					{NewCell(0, 0, &DoubleLetterEffect), NewCell(0, 1, &TripleLetterEffect), NewCell(0, 2, &DoubleWordEffect), NewCell(0, 3, &TripleWordEffect), NewCell(0, 4, &StartEffect)},
					{NewCell(1, 0, nil), NewCell(1, 1, nil), NewCell(1, 2, nil), NewCell(1, 3, nil), NewCell(1, 4, nil)},
					{NewCell(2, 0, nil), NewCell(2, 1, nil), NewCell(2, 2, nil), NewCell(2, 3, nil), NewCell(2, 4, nil)},
					{NewCell(3, 0, nil), NewCell(3, 1, nil), NewCell(3, 2, nil), NewCell(3, 3, nil), NewCell(3, 4, nil)},
					{NewCell(4, 0, nil), NewCell(4, 1, nil), NewCell(4, 2, nil), NewCell(4, 3, nil), NewCell(4, 4, nil)},
				},
				height: 5,
				width:  5,
			},
			ExpectError: false,
		},
		{
			Name:  "Test default board",
			Board: defaultBoard,
			ExpectedBoard: &Board{
				cells: [][]*Cell{
					{NewCell(0, 0, &TripleWordEffect), NewCell(0, 1, nil), NewCell(0, 2, nil), NewCell(0, 3, &DoubleLetterEffect), NewCell(0, 4, nil), NewCell(0, 5, nil), NewCell(0, 6, nil), NewCell(0, 7, &TripleWordEffect), NewCell(0, 8, nil), NewCell(0, 9, nil), NewCell(0, 10, nil), NewCell(0, 11, &DoubleLetterEffect), NewCell(0, 12, nil), NewCell(0, 13, nil), NewCell(0, 14, &TripleWordEffect)},
					{NewCell(1, 0, nil), NewCell(1, 1, &DoubleWordEffect), NewCell(1, 2, nil), NewCell(1, 3, nil), NewCell(1, 4, nil), NewCell(1, 5, &TripleLetterEffect), NewCell(1, 6, nil), NewCell(1, 7, nil), NewCell(1, 8, nil), NewCell(1, 9, &TripleLetterEffect), NewCell(1, 10, nil), NewCell(1, 11, nil), NewCell(1, 12, nil), NewCell(1, 13, &DoubleWordEffect), NewCell(1, 14, nil)},
					{NewCell(2, 0, nil), NewCell(2, 1, nil), NewCell(2, 2, &DoubleWordEffect), NewCell(2, 3, nil), NewCell(2, 4, nil), NewCell(2, 5, nil), NewCell(2, 6, &DoubleLetterEffect), NewCell(2, 7, nil), NewCell(2, 8, &DoubleLetterEffect), NewCell(2, 9, nil), NewCell(2, 10, nil), NewCell(2, 11, nil), NewCell(2, 12, &DoubleWordEffect), NewCell(2, 13, nil), NewCell(2, 14, nil)},
					{NewCell(3, 0, &DoubleLetterEffect), NewCell(3, 1, nil), NewCell(3, 2, nil), NewCell(3, 3, &DoubleWordEffect), NewCell(3, 4, nil), NewCell(3, 5, nil), NewCell(3, 6, nil), NewCell(3, 7, &DoubleLetterEffect), NewCell(3, 8, nil), NewCell(3, 9, nil), NewCell(3, 10, nil), NewCell(3, 11, &DoubleWordEffect), NewCell(3, 12, nil), NewCell(3, 13, nil), NewCell(3, 14, &DoubleLetterEffect)},
					{NewCell(4, 0, nil), NewCell(4, 1, nil), NewCell(4, 2, nil), NewCell(4, 3, nil), NewCell(4, 4, &DoubleWordEffect), NewCell(4, 5, nil), NewCell(4, 6, nil), NewCell(4, 7, nil), NewCell(4, 8, nil), NewCell(4, 9, nil), NewCell(4, 10, &DoubleWordEffect), NewCell(4, 11, nil), NewCell(4, 12, nil), NewCell(4, 13, nil), NewCell(4, 14, nil)},
					{NewCell(5, 0, nil), NewCell(5, 1, &TripleLetterEffect), NewCell(5, 2, nil), NewCell(5, 3, nil), NewCell(5, 4, nil), NewCell(5, 5, &TripleLetterEffect), NewCell(5, 6, nil), NewCell(5, 7, nil), NewCell(5, 8, nil), NewCell(5, 9, &TripleLetterEffect), NewCell(5, 10, nil), NewCell(5, 11, nil), NewCell(5, 12, nil), NewCell(5, 13, &TripleLetterEffect), NewCell(5, 14, nil)},
					{NewCell(6, 0, nil), NewCell(6, 1, nil), NewCell(6, 2, &DoubleLetterEffect), NewCell(6, 3, nil), NewCell(6, 4, nil), NewCell(6, 5, nil), NewCell(6, 6, &DoubleLetterEffect), NewCell(6, 7, nil), NewCell(6, 8, &DoubleLetterEffect), NewCell(6, 9, nil), NewCell(6, 10, nil), NewCell(6, 11, nil), NewCell(6, 12, &DoubleLetterEffect), NewCell(6, 13, nil), NewCell(6, 14, nil)},
					{NewCell(7, 0, &TripleWordEffect), NewCell(7, 1, nil), NewCell(7, 2, nil), NewCell(7, 3, &DoubleLetterEffect), NewCell(7, 4, nil), NewCell(7, 5, nil), NewCell(7, 6, nil), NewCell(7, 7, &StartEffect), NewCell(7, 8, nil), NewCell(7, 9, nil), NewCell(7, 10, nil), NewCell(7, 11, &DoubleLetterEffect), NewCell(7, 12, nil), NewCell(7, 13, nil), NewCell(7, 14, &TripleWordEffect)},
					{NewCell(8, 0, nil), NewCell(8, 1, nil), NewCell(8, 2, &DoubleLetterEffect), NewCell(8, 3, nil), NewCell(8, 4, nil), NewCell(8, 5, nil), NewCell(8, 6, &DoubleLetterEffect), NewCell(8, 7, nil), NewCell(8, 8, &DoubleLetterEffect), NewCell(8, 9, nil), NewCell(8, 10, nil), NewCell(8, 11, nil), NewCell(8, 12, &DoubleLetterEffect), NewCell(8, 13, nil), NewCell(8, 14, nil)},
					{NewCell(9, 0, nil), NewCell(9, 1, &TripleLetterEffect), NewCell(9, 2, nil), NewCell(9, 3, nil), NewCell(9, 4, nil), NewCell(9, 5, &TripleLetterEffect), NewCell(9, 6, nil), NewCell(9, 7, nil), NewCell(9, 8, nil), NewCell(9, 9, &TripleLetterEffect), NewCell(9, 10, nil), NewCell(9, 11, nil), NewCell(9, 12, nil), NewCell(9, 13, &TripleLetterEffect), NewCell(9, 14, nil)},
					{NewCell(10, 0, nil), NewCell(10, 1, nil), NewCell(10, 2, nil), NewCell(10, 3, nil), NewCell(10, 4, &DoubleWordEffect), NewCell(10, 5, nil), NewCell(10, 6, nil), NewCell(10, 7, nil), NewCell(10, 8, nil), NewCell(10, 9, nil), NewCell(10, 10, &DoubleWordEffect), NewCell(10, 11, nil), NewCell(10, 12, nil), NewCell(10, 13, nil), NewCell(10, 14, nil)},
					{NewCell(11, 0, &DoubleLetterEffect), NewCell(11, 1, nil), NewCell(11, 2, nil), NewCell(11, 3, &DoubleWordEffect), NewCell(11, 4, nil), NewCell(11, 5, nil), NewCell(11, 6, nil), NewCell(11, 7, &DoubleLetterEffect), NewCell(11, 8, nil), NewCell(11, 9, nil), NewCell(11, 10, nil), NewCell(11, 11, &DoubleWordEffect), NewCell(11, 12, nil), NewCell(11, 13, nil), NewCell(11, 14, &DoubleLetterEffect)},
					{NewCell(12, 0, nil), NewCell(12, 1, nil), NewCell(12, 2, &DoubleWordEffect), NewCell(12, 3, nil), NewCell(12, 4, nil), NewCell(12, 5, nil), NewCell(12, 6, &DoubleLetterEffect), NewCell(12, 7, nil), NewCell(12, 8, &DoubleLetterEffect), NewCell(12, 9, nil), NewCell(12, 10, nil), NewCell(12, 11, nil), NewCell(12, 12, &DoubleWordEffect), NewCell(12, 13, nil), NewCell(12, 14, nil)},
					{NewCell(13, 0, nil), NewCell(13, 1, &DoubleWordEffect), NewCell(13, 2, nil), NewCell(13, 3, nil), NewCell(13, 4, nil), NewCell(13, 5, &TripleLetterEffect), NewCell(13, 6, nil), NewCell(13, 7, nil), NewCell(13, 8, nil), NewCell(13, 9, &TripleLetterEffect), NewCell(13, 10, nil), NewCell(13, 11, nil), NewCell(13, 12, nil), NewCell(13, 13, &DoubleWordEffect), NewCell(13, 14, nil)},
					{NewCell(14, 0, &TripleWordEffect), NewCell(14, 1, nil), NewCell(14, 2, nil), NewCell(14, 3, &DoubleLetterEffect), NewCell(14, 4, nil), NewCell(14, 5, nil), NewCell(14, 6, nil), NewCell(14, 7, &TripleWordEffect), NewCell(14, 8, nil), NewCell(14, 9, nil), NewCell(14, 10, nil), NewCell(14, 11, &DoubleLetterEffect), NewCell(14, 12, nil), NewCell(14, 13, nil), NewCell(14, 14, &TripleWordEffect)},
				},
				height: 15,
				width:  15,
			},
			ExpectError: false,
		},
		{
			Name:  "Test board for test cases",
			Board: testBoard,
			ExpectedBoard: &Board{
				cells: [][]*Cell{
					{NewCell(0, 0, &TripleWordEffect), NewCell(0, 1, nil), NewCell(0, 2, &DoubleWordEffect), NewCell(0, 3, nil), NewCell(0, 4, &TripleWordEffect)},
					{NewCell(1, 0, nil), NewCell(1, 1, &DoubleLetterEffect), NewCell(1, 2, nil), NewCell(1, 3, &TripleLetterEffect), NewCell(1, 4, nil)},
					{nil, NewCell(2, 1, nil), NewCell(2, 2, &StartEffect), NewCell(2, 3, nil), nil},
					{NewCell(3, 0, nil), NewCell(3, 1, &TripleLetterEffect), NewCell(3, 2, nil), NewCell(3, 3, &DoubleLetterEffect), NewCell(3, 4, nil)},
					{NewCell(4, 0, &TripleWordEffect), NewCell(4, 1, nil), NewCell(4, 2, &DoubleWordEffect), NewCell(4, 3, nil), NewCell(4, 4, &TripleWordEffect)},
				},
				height: 5,
				width:  5,
			},
			ExpectError: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			board, err := FromString(tt.Board)
			if err != nil && board != nil {
				t.Errorf("FromString() returned error %v but also a board %v", err, board)
				return
			}
			if (err != nil) != tt.ExpectError {
				t.Errorf("FromString() error = %v, expect error %v", err, tt.ExpectError)
				return
			}
			if (board == nil) != (tt.ExpectedBoard == nil) {
				t.Errorf("FromString() board = %v, expect board %v", board, tt.ExpectedBoard)
				return
			}

			// Deep comparison of board cells
			if !reflect.DeepEqual(board, tt.ExpectedBoard) {
				t.Errorf("FromString() board = %v; want %v", board, tt.ExpectedBoard)
			}
		})
	}
}

func TestBoard_GetCell(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	tests := []struct {
		Name         string
		Coordinate   Coordinate
		ExpectedCell *Cell
		ExpectCell   bool
	}{
		{
			Name:         "Valid cell (2,2)",
			Coordinate:   Coordinate{Row: 2, Column: 2},
			ExpectedCell: NewCell(2, 2, &StartEffect),
			ExpectCell:   true,
		},
		{
			Name:         "Valid cell (0,0)",
			Coordinate:   Coordinate{Row: 0, Column: 0},
			ExpectedCell: NewCell(0, 0, &TripleWordEffect),
			ExpectCell:   true,
		},
		{
			Name:         "Valid cell (4,4)",
			Coordinate:   Coordinate{Row: 4, Column: 4},
			ExpectedCell: NewCell(4, 4, &TripleWordEffect),
			ExpectCell:   true,
		},
		{
			Name:         "Invalid cell (-1,0)",
			Coordinate:   Coordinate{Row: -1, Column: 0},
			ExpectedCell: nil,
			ExpectCell:   false,
		},
		{
			Name:         "Invalid cell (0,-1)",
			Coordinate:   Coordinate{Row: 0, Column: -1},
			ExpectedCell: nil,
			ExpectCell:   false,
		},
		{
			Name:         "Invalid cell (5,0)",
			Coordinate:   Coordinate{Row: 5, Column: 0},
			ExpectedCell: nil,
			ExpectCell:   false,
		},
		{
			Name:         "Invalid cell (0,5)",
			Coordinate:   Coordinate{Row: 0, Column: 5},
			ExpectedCell: nil,
			ExpectCell:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			cell := board.GetCell(tt.Coordinate)
			if (cell != nil) != tt.ExpectCell {
				t.Errorf("GetCell(%d, %d) error = %v, expect error %v", tt.Coordinate.Row, tt.Coordinate.Column, err, tt.ExpectCell)
				return
			}
			if !reflect.DeepEqual(cell, tt.ExpectedCell) {
				t.Errorf("GetCell(%d, %d) = %v; want %v", tt.Coordinate.Row, tt.Coordinate.Column, cell, tt.ExpectedCell)
			}
		})
	}
}

func TestBoard_HasAdjacentTileInDirection(t *testing.T) {
	// .....
	// .....
	// -.A.-
	// .....
	// .....

	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	board.cells[2][2].Tile = &tiles.Tile{Letter: 'A', Score: 1} // Place a tile at (2,2)

	tests := []struct {
		Name       string
		Coordinate Coordinate
		Direction  Direction
		Expected   bool
	}{
		{
			Name:       "Adjacent tile above",
			Coordinate: Coordinate{Row: 3, Column: 2},
			Direction:  Up(),
			Expected:   true,
		},
		{
			Name:       "Adjacent tile below",
			Coordinate: Coordinate{Row: 1, Column: 2},
			Direction:  Down(),
			Expected:   true,
		},
		{
			Name:       "Adjacent tile left",
			Coordinate: Coordinate{Row: 2, Column: 3},
			Direction:  Left(),
			Expected:   true,
		},
		{
			Name:       "Adjacent tile right",
			Coordinate: Coordinate{Row: 2, Column: 1},
			Direction:  Right(),
			Expected:   true,
		},
		{
			Name:       "No adjacent tile (empty cell)",
			Coordinate: Coordinate{Row: 2, Column: 1},
			Direction:  Left(),
			Expected:   false,
		},
		{
			Name:       "No adjacent tile (out of bounds)",
			Coordinate: Coordinate{Row: 0, Column: 0},
			Direction:  Left(),
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles left",
			Coordinate: Coordinate{Row: 1, Column: 1},
			Direction:  Left(),
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles right",
			Coordinate: Coordinate{Row: 1, Column: 1},
			Direction:  Right(),
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles up",
			Coordinate: Coordinate{Row: 1, Column: 1},
			Direction:  Up(),
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles down",
			Coordinate: Coordinate{Row: 1, Column: 1},
			Direction:  Down(),
			Expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			result := board.HasAdjacentTileInDirection(tt.Coordinate, tt.Direction)
			if result != tt.Expected {
				t.Errorf("hasAdjacentTileInDirection(%v, %v) = %v; want %v", tt.Coordinate, tt.Direction, result, tt.Expected)
			}
		})
	}
}

func TestBoard_SetTile(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	board.cells[2][2].Tile = &tiles.Tile{Letter: 'B', Score: 1} // Place a tile at (2,2)

	tests := []struct {
		Name          string
		TilePlacement []TilePlacement
		ExpectError   bool
	}{
		{
			Name: "Valid cell (1,1) - empty cell",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 1, Column: 1}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: false,
		},
		{
			Name: "Valid cell (0,0) - empty cell",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: tiles.Tile{Letter: 'C', Score: 3}},
			},
			ExpectError: false,
		},
		{
			Name: "Invalid cell (-1,0)",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: -1, Column: 0}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: true,
		},
		{
			Name: "Invalid cell (0,-1)",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 0, Column: -1}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: true,
		},
		{
			Name: "Invalid cell (5,0)",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 5, Column: 0}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: true,
		},
		{
			Name: "Invalid cell (0,5)",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 0, Column: 5}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: true,
		},
		{
			Name: "Invalid cell (2,2) - not empty cell",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 2, Column: 2}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: true,
		},
		{
			Name: "Check no partial update on error (2,2) - not empty cell",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: tiles.Tile{Letter: 'C', Score: 3}},
				{Coordinate: Coordinate{Row: 2, Column: 2}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: true,
		},
		{
			Name: "Multiple placements (all valid)",
			TilePlacement: []TilePlacement{
				{Coordinate: Coordinate{Row: 0, Column: 2}, Tile: tiles.Tile{Letter: 'C', Score: 3}},
				{Coordinate: Coordinate{Row: 1, Column: 2}, Tile: tiles.Tile{Letter: 'A', Score: 1}},
			},
			ExpectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := board.SetTile(tt.TilePlacement...)
			if (err != nil) != tt.ExpectError {
				t.Errorf("SetTile(%v) error = %v, expect error %v", tt.TilePlacement, err, tt.ExpectError)
			}
			if tt.ExpectError {
				// Check no partial update happened
				for _, placement := range tt.TilePlacement {
					cell := board.GetCell(placement.Coordinate)
					if cell != nil && cell.Tile != nil && *cell.Tile == placement.Tile {
						t.Errorf("SetTile(%v) partially updated cell at %v despite error", tt.TilePlacement, placement.Coordinate)
					}
				}
				return
			}

			for _, placement := range tt.TilePlacement {
				cell := board.GetCell(placement.Coordinate)
				if cell == nil {
					t.Fatalf("Failed to get cell at %v", placement.Coordinate)
				}
				if cell.Tile == nil {
					t.Fatalf("Cell at %v has no tile after placement", placement.Coordinate)
				}
				if !reflect.DeepEqual(*cell.Tile, placement.Tile) {
					t.Errorf("Cell at %v has tile %v; want %v", placement.Coordinate, cell.Tile, placement.Tile)
				}
				if cell.IsEmpty() {
					t.Errorf("Cell at %v is empty after placement; want not empty", placement.Coordinate)
				}
			}
		})
	}
}

func TestBoard_HasAdjacentTile(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	board.cells[2][2].Tile = &tiles.Tile{Letter: 'A', Score: 1} // Place a tile at (2,2)

	tests := []struct {
		Name       string
		Coordinate Coordinate
		Expected   bool
	}{
		{
			Name:       "Adjacent tile above",
			Coordinate: Coordinate{Row: 3, Column: 2},
			Expected:   true,
		},
		{
			Name:       "Adjacent tile below",
			Coordinate: Coordinate{Row: 1, Column: 2},
			Expected:   true,
		},
		{
			Name:       "Adjacent tile left",
			Coordinate: Coordinate{Row: 2, Column: 3},
			Expected:   true,
		},
		{
			Name:       "Adjacent tile right",
			Coordinate: Coordinate{Row: 2, Column: 1},
			Expected:   true,
		},
		{
			Name:       "No adjacent tile (out of bounds)",
			Coordinate: Coordinate{Row: 0, Column: 0},
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles top left",
			Coordinate: Coordinate{Row: 1, Column: 1},
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles top right",
			Coordinate: Coordinate{Row: 1, Column: 3},
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles bottom left",
			Coordinate: Coordinate{Row: 3, Column: 1},
			Expected:   false,
		},
		{
			Name:       "No adjacent tiles bottom right",
			Coordinate: Coordinate{Row: 3, Column: 3},
			Expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			result := board.HasAdjacentTile(tt.Coordinate)
			if result != tt.Expected {
				t.Errorf("HasAdjacentTile(%v) = %v; want %v", tt.Coordinate, result, tt.Expected)
			}
		})
	}
}

func TestBoard_GetColumn(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	tests := []struct {
		Name           string
		ColumnIndex    int
		ExpectedColumn []*Cell
		ExpectError    bool
	}{
		{
			Name:        "Valid column index 0",
			ColumnIndex: 0,
			ExpectedColumn: []*Cell{
				NewCell(0, 0, &TripleWordEffect),
				NewCell(1, 0, nil),
				nil,
				NewCell(3, 0, nil),
				NewCell(4, 0, &TripleWordEffect),
			},
			ExpectError: false,
		},
		{
			Name:        "Valid column index 2",
			ColumnIndex: 2,
			ExpectedColumn: []*Cell{
				NewCell(0, 2, &DoubleWordEffect),
				NewCell(1, 2, nil),
				NewCell(2, 2, &StartEffect),
				NewCell(3, 2, nil),
				NewCell(4, 2, &DoubleWordEffect),
			},
			ExpectError: false,
		},
		{
			Name:           "Invalid column index -1",
			ColumnIndex:    -1,
			ExpectedColumn: nil,
			ExpectError:    true,
		},
		{
			Name:           "Invalid column index 5",
			ColumnIndex:    5,
			ExpectedColumn: nil,
			ExpectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			column, err := board.GetColumn(tt.ColumnIndex)
			if (err != nil) != tt.ExpectError {
				t.Errorf("GetColumn(%d) error = %v, expect error %v", tt.ColumnIndex, err, tt.ExpectError)
				return
			}
			if (column == nil) != (tt.ExpectedColumn == nil) {
				t.Errorf("GetColumn(%d) column = %v, expect column %v", tt.ColumnIndex, column, tt.ExpectedColumn)
				return
			}
			if !reflect.DeepEqual(column, tt.ExpectedColumn) {
				t.Errorf("GetColumn(%d) = %v; want %v", tt.ColumnIndex, column, tt.ExpectedColumn)
			}
		})
	}
}

func TestBoard_GetRow(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	tests := []struct {
		Name        string
		RowIndex    int
		ExpectedRow []*Cell
		ExpectError bool
	}{
		{
			Name:     "Valid row index 0",
			RowIndex: 0,
			ExpectedRow: []*Cell{
				NewCell(0, 0, &TripleWordEffect),
				NewCell(0, 1, nil),
				NewCell(0, 2, &DoubleWordEffect),
				NewCell(0, 3, nil),
				NewCell(0, 4, &TripleWordEffect),
			},
			ExpectError: false,
		},
		{
			Name:     "Valid row index 2",
			RowIndex: 2,
			ExpectedRow: []*Cell{
				nil,
				NewCell(2, 1, nil),
				NewCell(2, 2, &StartEffect),
				NewCell(2, 3, nil),
				nil,
			},
			ExpectError: false,
		},
		{
			Name:        "Invalid row index -1",
			RowIndex:    -1,
			ExpectedRow: nil,
			ExpectError: true,
		},
		{
			Name:        "Invalid row index 5",
			RowIndex:    5,
			ExpectedRow: nil,
			ExpectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			row, err := board.GetRow(tt.RowIndex)
			if (err != nil) != tt.ExpectError {
				t.Errorf("GetRow(%d) error = %v, expect error %v", tt.RowIndex, err, tt.ExpectError)
				return
			}
			if (row == nil) != (tt.ExpectedRow == nil) {
				t.Errorf("GetRow(%d) row = %v, expect row %v", tt.RowIndex, row, tt.ExpectedRow)
				return
			}
			if !reflect.DeepEqual(row, tt.ExpectedRow) {
				t.Errorf("GetRow(%d) = %v; want %v", tt.RowIndex, row, tt.ExpectedRow)
			}
		})
	}
}

func TestBoard_GetState(t *testing.T) {
	defaultBoard, err := Default()
	if err != nil {
		t.Fatalf("Failed to create default board: %v", err)
	}

	state := defaultBoard.GetState()
	if len(state) != 0 {
		t.Errorf("Expected empty state for new board, got %v", state)
	}

	tiles := []TilePlacement{
		{Coordinate: Coordinate{Row: 7, Column: 7}, Tile: tiles.Tile{Letter: 'H', Score: 4}},
		{Coordinate: Coordinate{Row: 7, Column: 8}, Tile: tiles.Tile{Letter: 'E', Score: 1}},
		{Coordinate: Coordinate{Row: 7, Column: 9}, Tile: tiles.Tile{Letter: 'L', Score: 1}},
		{Coordinate: Coordinate{Row: 7, Column: 10}, Tile: tiles.Tile{Letter: 'L', Score: 1}},
		{Coordinate: Coordinate{Row: 7, Column: 11}, Tile: tiles.Tile{Letter: 'O', Score: 1}},
	}

	if err := defaultBoard.SetTile(tiles...); err != nil {
		t.Fatalf("Failed to set tiles on board: %v", err)
	}

	state = defaultBoard.GetState()
	if !reflect.DeepEqual(state, tiles) {
		t.Errorf("Expected state %v, got %v", tiles, state)
	}
}

func TestBoard_Encode(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	encoding := board.Encode()
	if encoding != testBoard {
		t.Errorf("Encode() = %v; want %v", encoding, testBoard)
	}

	board, err = Default()
	if err != nil {
		t.Fatalf("Failed to create default board: %v", err)
	}

	encoding = board.Encode()
	if encoding != defaultBoard {
		t.Errorf("Encode() = %v; want %v", encoding, defaultBoard)
	}
}
