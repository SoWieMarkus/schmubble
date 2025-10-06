package game

import (
	_ "embed"
	"fmt"
	"reflect"
	"testing"
)

var (
	doubleLetterEffect = DoubleLetterEffect()
	tripleLetterEffect = TripleLetterEffect()
	doubleWordEffect   = DoubleWordEffect()
	tripleWordEffect   = TripleWordEffect()
	startEffect        = StartEffect()
)

func getSafeMove(subMoves []Placement) Move {
	move, err := NewMove(subMoves)
	if err != nil {
		panic(err)
	}
	return *move
}

//go:embed boards/test.board
var testBoard string

func TestBoard_Default(t *testing.T) {
	board, err := Default()
	if err != nil {
		t.Fatalf("Default() returned an error: %v", err)
	}
	if board == nil {
		t.Fatalf("Default() returned nil board")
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
			Board: ".....\n.....\n.....\n.....\n....-",
			ExpectedBoard: &Board{
				Cells: [][]*Cell{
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
				Cells: [][]*Cell{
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
			Board: fmt.Sprintf("%c%c%c%c%c\n.....\n.....\n.....\n.....", DoubleLetterEffectCode, TripleLetterEffectCode, DoubleWordEffectCode, TripleWordEffectCode, StartEffectCode),
			ExpectedBoard: &Board{
				Cells: [][]*Cell{
					{NewCell(0, 0, &doubleLetterEffect), NewCell(0, 1, &tripleLetterEffect), NewCell(0, 2, &doubleWordEffect), NewCell(0, 3, &tripleWordEffect), NewCell(0, 4, &startEffect)},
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
				Cells: [][]*Cell{
					{NewCell(0, 0, &tripleWordEffect), NewCell(0, 1, nil), NewCell(0, 2, nil), NewCell(0, 3, &doubleLetterEffect), NewCell(0, 4, nil), NewCell(0, 5, nil), NewCell(0, 6, nil), NewCell(0, 7, &tripleWordEffect), NewCell(0, 8, nil), NewCell(0, 9, nil), NewCell(0, 10, nil), NewCell(0, 11, &doubleLetterEffect), NewCell(0, 12, nil), NewCell(0, 13, nil), NewCell(0, 14, &tripleWordEffect)},
					{NewCell(1, 0, nil), NewCell(1, 1, &doubleWordEffect), NewCell(1, 2, nil), NewCell(1, 3, nil), NewCell(1, 4, nil), NewCell(1, 5, &tripleLetterEffect), NewCell(1, 6, nil), NewCell(1, 7, nil), NewCell(1, 8, nil), NewCell(1, 9, &tripleLetterEffect), NewCell(1, 10, nil), NewCell(1, 11, nil), NewCell(1, 12, nil), NewCell(1, 13, &doubleWordEffect), NewCell(1, 14, nil)},
					{NewCell(2, 0, nil), NewCell(2, 1, nil), NewCell(2, 2, &doubleWordEffect), NewCell(2, 3, nil), NewCell(2, 4, nil), NewCell(2, 5, nil), NewCell(2, 6, &doubleLetterEffect), NewCell(2, 7, nil), NewCell(2, 8, &doubleLetterEffect), NewCell(2, 9, nil), NewCell(2, 10, nil), NewCell(2, 11, nil), NewCell(2, 12, &doubleWordEffect), NewCell(2, 13, nil), NewCell(2, 14, nil)},
					{NewCell(3, 0, &doubleLetterEffect), NewCell(3, 1, nil), NewCell(3, 2, nil), NewCell(3, 3, &doubleWordEffect), NewCell(3, 4, nil), NewCell(3, 5, nil), NewCell(3, 6, nil), NewCell(3, 7, &doubleLetterEffect), NewCell(3, 8, nil), NewCell(3, 9, nil), NewCell(3, 10, nil), NewCell(3, 11, &doubleWordEffect), NewCell(3, 12, nil), NewCell(3, 13, nil), NewCell(3, 14, &doubleLetterEffect)},
					{NewCell(4, 0, nil), NewCell(4, 1, nil), NewCell(4, 2, nil), NewCell(4, 3, nil), NewCell(4, 4, &doubleWordEffect), NewCell(4, 5, nil), NewCell(4, 6, nil), NewCell(4, 7, nil), NewCell(4, 8, nil), NewCell(4, 9, nil), NewCell(4, 10, &doubleWordEffect), NewCell(4, 11, nil), NewCell(4, 12, nil), NewCell(4, 13, nil), NewCell(4, 14, nil)},
					{NewCell(5, 0, nil), NewCell(5, 1, &tripleLetterEffect), NewCell(5, 2, nil), NewCell(5, 3, nil), NewCell(5, 4, nil), NewCell(5, 5, &tripleLetterEffect), NewCell(5, 6, nil), NewCell(5, 7, nil), NewCell(5, 8, nil), NewCell(5, 9, &tripleLetterEffect), NewCell(5, 10, nil), NewCell(5, 11, nil), NewCell(5, 12, nil), NewCell(5, 13, &tripleLetterEffect), NewCell(5, 14, nil)},
					{NewCell(6, 0, nil), NewCell(6, 1, nil), NewCell(6, 2, &doubleLetterEffect), NewCell(6, 3, nil), NewCell(6, 4, nil), NewCell(6, 5, nil), NewCell(6, 6, &doubleLetterEffect), NewCell(6, 7, nil), NewCell(6, 8, &doubleLetterEffect), NewCell(6, 9, nil), NewCell(6, 10, nil), NewCell(6, 11, nil), NewCell(6, 12, &doubleLetterEffect), NewCell(6, 13, nil), NewCell(6, 14, nil)},
					{NewCell(7, 0, &tripleWordEffect), NewCell(7, 1, nil), NewCell(7, 2, nil), NewCell(7, 3, &doubleLetterEffect), NewCell(7, 4, nil), NewCell(7, 5, nil), NewCell(7, 6, nil), NewCell(7, 7, &startEffect), NewCell(7, 8, nil), NewCell(7, 9, nil), NewCell(7, 10, nil), NewCell(7, 11, &doubleLetterEffect), NewCell(7, 12, nil), NewCell(7, 13, nil), NewCell(7, 14, &tripleWordEffect)},
					{NewCell(8, 0, nil), NewCell(8, 1, nil), NewCell(8, 2, &doubleLetterEffect), NewCell(8, 3, nil), NewCell(8, 4, nil), NewCell(8, 5, nil), NewCell(8, 6, &doubleLetterEffect), NewCell(8, 7, nil), NewCell(8, 8, &doubleLetterEffect), NewCell(8, 9, nil), NewCell(8, 10, nil), NewCell(8, 11, nil), NewCell(8, 12, &doubleLetterEffect), NewCell(8, 13, nil), NewCell(8, 14, nil)},
					{NewCell(9, 0, nil), NewCell(9, 1, &tripleLetterEffect), NewCell(9, 2, nil), NewCell(9, 3, nil), NewCell(9, 4, nil), NewCell(9, 5, &tripleLetterEffect), NewCell(9, 6, nil), NewCell(9, 7, nil), NewCell(9, 8, nil), NewCell(9, 9, &tripleLetterEffect), NewCell(9, 10, nil), NewCell(9, 11, nil), NewCell(9, 12, nil), NewCell(9, 13, &tripleLetterEffect), NewCell(9, 14, nil)},
					{NewCell(10, 0, nil), NewCell(10, 1, nil), NewCell(10, 2, nil), NewCell(10, 3, nil), NewCell(10, 4, &doubleWordEffect), NewCell(10, 5, nil), NewCell(10, 6, nil), NewCell(10, 7, nil), NewCell(10, 8, nil), NewCell(10, 9, nil), NewCell(10, 10, &doubleWordEffect), NewCell(10, 11, nil), NewCell(10, 12, nil), NewCell(10, 13, nil), NewCell(10, 14, nil)},
					{NewCell(11, 0, &doubleLetterEffect), NewCell(11, 1, nil), NewCell(11, 2, nil), NewCell(11, 3, &doubleWordEffect), NewCell(11, 4, nil), NewCell(11, 5, nil), NewCell(11, 6, nil), NewCell(11, 7, &doubleLetterEffect), NewCell(11, 8, nil), NewCell(11, 9, nil), NewCell(11, 10, nil), NewCell(11, 11, &doubleWordEffect), NewCell(11, 12, nil), NewCell(11, 13, nil), NewCell(11, 14, &doubleLetterEffect)},
					{NewCell(12, 0, nil), NewCell(12, 1, nil), NewCell(12, 2, &doubleWordEffect), NewCell(12, 3, nil), NewCell(12, 4, nil), NewCell(12, 5, nil), NewCell(12, 6, &doubleLetterEffect), NewCell(12, 7, nil), NewCell(12, 8, &doubleLetterEffect), NewCell(12, 9, nil), NewCell(12, 10, nil), NewCell(12, 11, nil), NewCell(12, 12, &doubleWordEffect), NewCell(12, 13, nil), NewCell(12, 14, nil)},
					{NewCell(13, 0, nil), NewCell(13, 1, &doubleWordEffect), NewCell(13, 2, nil), NewCell(13, 3, nil), NewCell(13, 4, nil), NewCell(13, 5, &tripleLetterEffect), NewCell(13, 6, nil), NewCell(13, 7, nil), NewCell(13, 8, nil), NewCell(13, 9, &tripleLetterEffect), NewCell(13, 10, nil), NewCell(13, 11, nil), NewCell(13, 12, nil), NewCell(13, 13, &doubleWordEffect), NewCell(13, 14, nil)},
					{NewCell(14, 0, &tripleWordEffect), NewCell(14, 1, nil), NewCell(14, 2, nil), NewCell(14, 3, &doubleLetterEffect), NewCell(14, 4, nil), NewCell(14, 5, nil), NewCell(14, 6, nil), NewCell(14, 7, &tripleWordEffect), NewCell(14, 8, nil), NewCell(14, 9, nil), NewCell(14, 10, nil), NewCell(14, 11, &doubleLetterEffect), NewCell(14, 12, nil), NewCell(14, 13, nil), NewCell(14, 14, &tripleWordEffect)},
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
				Cells: [][]*Cell{
					{NewCell(0, 0, &tripleWordEffect), NewCell(0, 1, nil), NewCell(0, 2, &doubleWordEffect), NewCell(0, 3, nil), NewCell(0, 4, &tripleWordEffect)},
					{NewCell(1, 0, nil), NewCell(1, 1, &doubleLetterEffect), NewCell(1, 2, nil), NewCell(1, 3, &tripleLetterEffect), NewCell(1, 4, nil)},
					{nil, NewCell(2, 1, nil), NewCell(2, 2, &startEffect), NewCell(2, 3, nil), nil},
					{NewCell(3, 0, nil), NewCell(3, 1, &tripleLetterEffect), NewCell(3, 2, nil), NewCell(3, 3, &doubleLetterEffect), NewCell(3, 4, nil)},
					{NewCell(4, 0, &tripleWordEffect), NewCell(4, 1, nil), NewCell(4, 2, &doubleWordEffect), NewCell(4, 3, nil), NewCell(4, 4, &tripleWordEffect)},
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
		ExpectError  bool
	}{
		{
			Name:         "Valid cell (2,2)",
			Coordinate:   Coordinate{Row: 2, Column: 2},
			ExpectedCell: NewCell(2, 2, &startEffect),
			ExpectError:  false,
		},
		{
			Name:         "Valid cell (0,0)",
			Coordinate:   Coordinate{Row: 0, Column: 0},
			ExpectedCell: NewCell(0, 0, &tripleWordEffect),
			ExpectError:  false,
		},
		{
			Name:         "Valid cell (4,4)",
			Coordinate:   Coordinate{Row: 4, Column: 4},
			ExpectedCell: NewCell(4, 4, &tripleWordEffect),
			ExpectError:  false,
		},
		{
			Name:         "Invalid cell (-1,0)",
			Coordinate:   Coordinate{Row: -1, Column: 0},
			ExpectedCell: nil,
			ExpectError:  true,
		},
		{
			Name:         "Invalid cell (0,-1)",
			Coordinate:   Coordinate{Row: 0, Column: -1},
			ExpectedCell: nil,
			ExpectError:  true,
		},
		{
			Name:         "Invalid cell (5,0)",
			Coordinate:   Coordinate{Row: 5, Column: 0},
			ExpectedCell: nil,
			ExpectError:  true,
		},
		{
			Name:         "Invalid cell (0,5)",
			Coordinate:   Coordinate{Row: 0, Column: 5},
			ExpectedCell: nil,
			ExpectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			cell, err := board.GetCell(tt.Coordinate)
			if (err != nil) != tt.ExpectError {
				t.Errorf("GetCell(%d, %d) error = %v, expect error %v", tt.Coordinate.Row, tt.Coordinate.Column, err, tt.ExpectError)
				return
			}
			if !reflect.DeepEqual(cell, tt.ExpectedCell) {
				t.Errorf("GetCell(%d, %d) = %v; want %v", tt.Coordinate.Row, tt.Coordinate.Column, cell, tt.ExpectedCell)
			}
		})
	}
}

func TestBoard_hasAdjacentTileInDirection(t *testing.T) {
	// .....
	// .....
	// -.A.-
	// .....
	// .....

	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	board.Cells[2][2].Tile = &Tile{Letter: 'A', Score: 1} // Place a tile at (2,2)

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

func TestBoard_ApplyMove(t *testing.T) {
	// .....
	// .....
	// -.A.-
	// .....
	// .....

	tests := []struct {
		Name        string
		Move        Move
		ExpectError bool
	}{
		{
			Name: "Valid move",
			Move: getSafeMove([]Placement{
				{Coordinate: Coordinate{Row: 2, Column: 1}, Tile: Tile{Letter: 'B', Score: 3}},
				{Coordinate: Coordinate{Row: 2, Column: 3}, Tile: Tile{Letter: 'C', Score: 3}},
			}),
			ExpectError: false,
		},
		{
			Name: "Valid move with exisiting non locked tile",
			Move: getSafeMove([]Placement{
				{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: Tile{Letter: 'B', Score: 3}},
				{Coordinate: Coordinate{Row: 0, Column: 1}, Tile: Tile{Letter: 'C', Score: 3}},
			}),
			ExpectError: false,
		},
		{
			Name: "Invalid move - cell is nil",
			Move: getSafeMove([]Placement{
				{Coordinate: Coordinate{Row: 2, Column: 0}, Tile: Tile{Letter: 'B', Score: 3}},
			}),
			ExpectError: true,
		},
		{
			Name: "Invalid move - cell out of bounds min",
			Move: getSafeMove([]Placement{
				{Coordinate: Coordinate{Row: -1, Column: -1}, Tile: Tile{Letter: 'B', Score: 3}},
			}),
			ExpectError: true,
		},
		{
			Name: "Invalid move - cell out of bounds max",
			Move: getSafeMove([]Placement{
				{Coordinate: Coordinate{Row: 100, Column: 100}, Tile: Tile{Letter: 'B', Score: 3}},
			}),
			ExpectError: true,
		},
		{
			Name: "Invalid move - cell is already occupied",
			Move: getSafeMove([]Placement{
				{Coordinate: Coordinate{Row: 2, Column: 2}, Tile: Tile{Letter: 'B', Score: 3}},
			}),
			ExpectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			board, err := FromString(testBoard)
			if err != nil {
				t.Fatalf("Failed to create board from string: %v", err)
			}

			board.Cells[2][2].Tile = &Tile{Letter: 'A', Score: 1}
			board.Cells[2][2].IsLocked = true

			// Check to see if we can place tile on non locked but not empty cell
			board.Cells[0][0].Tile = &Tile{Letter: 'A', Score: 1}
			board.Cells[0][0].IsLocked = false

			err = board.ApplyMove(tt.Move)
			if (err != nil) != tt.ExpectError {
				t.Errorf("ApplyMove(%v) error = %v, expect error %v", tt.Move, err, tt.ExpectError)
			}

			// No need to check further if we expected an error
			if tt.ExpectError {
				return
			}

			// Check that all cells are updated correctly
			for _, subMove := range tt.Move.TilesToPlace {
				cell, err := board.GetCell(subMove.Coordinate)
				if err != nil {
					t.Fatalf("Failed to get cell at %v: %v", subMove.Coordinate, err)
				}
				if cell.Tile == nil || *cell.Tile != subMove.Tile {
					t.Errorf("Cell at %v has tile %v; want %v", subMove.Coordinate, cell.Tile, subMove.Tile)
				}
				if !cell.IsLocked {
					t.Errorf("Cell at %v is not locked after move", subMove.Coordinate)
				}
			}
		})
	}
}

func TestBoard_SetTile(t *testing.T) {
	board, err := FromString(testBoard)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}

	board.Cells[2][2].Tile = &Tile{Letter: 'B', Score: 1} // Place a tile at (2,2)
	board.Cells[2][2].IsLocked = true

	board.Cells[0][0].Tile = &Tile{Letter: 'B', Score: 1} // Place a tile at (0,0)
	board.Cells[0][0].IsLocked = false

	tests := []struct {
		Name        string
		Coordinate  Coordinate
		Tile        Tile
		ExpectError bool
	}{
		{
			Name:        "Valid cell (1,1) - empty cell",
			Coordinate:  Coordinate{Row: 1, Column: 1},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: false,
		},
		{
			Name:        "Valid cell (0,0) - with non locked existing tile",
			Coordinate:  Coordinate{Row: 0, Column: 0},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: false,
		},
		{
			Name:        "Invalid cell (-1,0)",
			Coordinate:  Coordinate{Row: -1, Column: 0},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: true,
		},
		{
			Name:        "Invalid cell (0,-1)",
			Coordinate:  Coordinate{Row: 0, Column: -1},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: true,
		},
		{
			Name:        "Invalid cell (5,0)",
			Coordinate:  Coordinate{Row: 5, Column: 0},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: true,
		},
		{
			Name:        "Invalid cell (0,5)",
			Coordinate:  Coordinate{Row: 0, Column: 5},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: true,
		},
		{
			Name:        "Invalid cell (2,2) - locked cell",
			Coordinate:  Coordinate{Row: 2, Column: 2},
			Tile:        Tile{Letter: 'A', Score: 1},
			ExpectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := board.SetTile(tt.Coordinate, tt.Tile)
			if (err != nil) != tt.ExpectError {
				t.Errorf("SetCell(%d, %d) error = %v, expect error %v", tt.Coordinate.Row, tt.Coordinate.Column, err, tt.ExpectError)
				return
			}
			if tt.ExpectError {
				return
			}

			cell, err := board.GetCell(tt.Coordinate)
			if err != nil {
				t.Fatalf("Failed to get cell at %v: %v", tt.Coordinate, err)
			}
			if cell.Tile == nil || *cell.Tile != tt.Tile || !cell.IsLocked {
				t.Errorf("Cell at %v has tile %v; want %v", tt.Coordinate, cell.Tile, tt.Tile)
			}
		})
	}
}

func TestBoard_DetermineSinglePlacementAxis(t *testing.T) {
	// TODO
}

func TestBoard_GetAdjacentWords(t *testing.T) {
	// TODO
}

func TestBoard_GetWord(t *testing.T) {
	// TODO
}
