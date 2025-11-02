package engine

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/testlib"
)

func TestValidator_NewValidator(t *testing.T) {
	board, err := board.Default()
	if err != nil {
		t.Fatalf("Failed to create default board: %v", err)
	}
	validator := NewValidator(board)

	if validator == nil {
		t.Errorf("NewValidator() = nil; want non-nil")
	}
}

func TestValidator_ValidateAxis(t *testing.T) {
	horizontal := board.Horizontal()
	vertical := board.Vertical()

	tests := []struct {
		Name               string
		ExistingBoardTiles []board.TilePlacement
		Placements         []board.TilePlacement
		ExpectedAxis       *board.Axis
		ExpectedError      error
	}{
		{
			Name: "Single placement with adjacent tile vertically (up)",
			// .....
			// .....
			// ..A..
			// ..+..
			// .....
			ExistingBoardTiles: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 3, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  &vertical,
			ExpectedError: nil,
		},
		{
			Name: "Single placement with adjacent tile vertically (down)",
			// .....
			// ..+..
			// ..A..
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  &vertical,
			ExpectedError: nil,
		},
		{
			Name: "Single placement with adjacent tile horizontally (left)",
			// .....
			// .....
			// .+A..
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 1}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  &horizontal,
			ExpectedError: nil,
		},
		{
			Name: "Single placement with adjacent tile horizontally (right)",
			// .....
			// .....
			// ..A+.
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  &horizontal,
			ExpectedError: nil,
		},
		{
			Name: "Single placement with no adjacent tiles",
			// .....
			// ...+.
			// ..A..
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  nil,
			ExpectedError: ErrValidatorNoAxisDetermined,
		},
		{
			Name: "Multiple placements aligned horizontally",
			// .....
			// .....
			// .+++.
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 1}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  &horizontal,
			ExpectedError: nil,
		},
		{
			Name: "Multiple placements aligned vertically",
			// .....
			// ..+..
			// ..+..
			// ..+..
			// .....
			ExistingBoardTiles: []board.TilePlacement{},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 3, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  &vertical,
			ExpectedError: nil,
		},
		{
			Name: "No placements provided",
			// .....
			// .....
			// .....
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{},
			Placements:         []board.TilePlacement{},
			ExpectedAxis:       nil,
			ExpectedError:      ErrValidatorNoPlacements,
		},
		{
			Name: "Not aligned placements",
			// .....
			// .+...
			// ..+..
			// ...+.
			// .....
			ExistingBoardTiles: []board.TilePlacement{},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 1}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 3, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  nil,
			ExpectedError: ErrValidatorPlacementsNotAligned,
		},
		{
			Name: "Duplicate placements",
			// .....
			// .....
			// ..+..
			// .....
			// .....
			ExistingBoardTiles: []board.TilePlacement{},
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedAxis:  nil,
			ExpectedError: ErrValidatorDuplicatePlacement(2, 2),
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			boardString := ".....\n.....\n..S..\n.....\n....."
			board, err := board.FromString(boardString)
			if err != nil {
				t.Fatalf("Failed to create board from string: %v", err)
			}
			validator := NewValidator(board)
			if err := board.SetTile(tt.ExistingBoardTiles...); err != nil {
				t.Fatalf("Failed to set existing board tiles: %v", err)
			}

			axis, err := validator.ValidateAxis(tt.Placements)
			if !testlib.CompareErrors(err, tt.ExpectedError) {
				t.Errorf("ValidateAxis() error = %v; want error: %v", err, tt.ExpectedError)
			}

			if err != nil && axis != nil {
				t.Errorf("ValidateAxis() returned axis %v on error; want nil", axis)
			}

			if !reflect.DeepEqual(axis, tt.ExpectedAxis) {
				t.Errorf("ValidateAxis() = %v; want %v", axis, tt.ExpectedAxis)
			}
		})
	}
}

func TestValidator_ValidateNoDuplicates(t *testing.T) {
	boardString := ".....\n.....\n..S..\n.....\n....."
	testBoard, err := board.FromString(boardString)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}
	validator := NewValidator(testBoard)

	tests := []struct {
		name          string
		placements    []board.TilePlacement
		expectedError error
	}{
		{
			name: "No duplicates",
			// .....
			// .++..
			// .....
			// .....
			// .....
			placements: []board.TilePlacement{

				{Coordinate: board.Coordinate{Row: 1, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			expectedError: nil,
		},
		{
			name: "With duplicates",
			// .....
			// .+...
			// .....
			// .....
			// .....
			placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 1, Column: 1}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			expectedError: ErrValidatorDuplicatePlacement(1, 1),
		},
		{
			name: "Empty placements",
			// .....
			// .....
			// .....
			// .....
			// .....
			placements:    []board.TilePlacement{},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateNoDuplicates(tt.placements)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("ValidateNoDuplicates() error = %v; want error: %v", err, tt.expectedError)
			}
		})
	}
}

func TestValidator_ValidateCellsExistAndAreEmpty(t *testing.T) {
	boardString := "#####\n.....\n..S..\n.....\n#####"
	testBoard, err := board.FromString(boardString)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}
	tiles := []board.TilePlacement{
		{Coordinate: board.Coordinate{Row: 3, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
		{Coordinate: board.Coordinate{Row: 3, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
	}
	err = testBoard.SetTile(tiles...)
	if err != nil {
		t.Fatalf("Failed to set tiles on test board: %v", err)
	}
	validator := NewValidator(testBoard)
	tests := []struct {
		Name          string
		Placements    []board.TilePlacement
		ExpectedError error
	}{
		{
			Name: "All placements valid and empty",
			// #####
			// .++..
			// .....
			// AB...
			// #####
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: nil,
		},
		{
			//  +
			// #####
			// .....
			// .....
			// AB...
			// #####
			//  +
			Name: "Placements out of bound",
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: -1, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 5, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: ErrValidatorInvalidCell(-1, 1),
		},
		{
			Name: "Placements on border cells",
			// #+###
			// .....
			// .....
			// AB...
			// #####
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 0, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			ExpectedError: ErrValidatorInvalidCell(0, 1),
		},
		{
			Name: "Placements on non empty cells",
			// #####
			// .....
			// .....
			// A++..
			// #####
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 3, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 3, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			ExpectedError: ErrValidatorInvalidCell(3, 1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := validator.ValidateCellsExistAndAreEmpty(tt.Placements)
			if !testlib.CompareErrors(err, tt.ExpectedError) {
				t.Errorf("ValidateCellsExistAndAreEmpty() error = %v; want error: %v", err, tt.ExpectedError)
			}
		})
	}
}

func TestValidator_ValidateAdjacentTiles(t *testing.T) {
	boardString := ".....\n.....\n..S..\n.....\n....."
	testBoard, err := board.FromString(boardString)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}
	if err := testBoard.SetTile(board.TilePlacement{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}}); err != nil {
		t.Fatalf("Failed to set tile on test board: %v", err)
	}
	validator := NewValidator(testBoard)

	tests := []struct {
		Name          string
		Placements    []board.TilePlacement
		ExpectedError error
	}{
		{
			Name: "Placement adjacent to existing tile (down)",
			// .....
			// ..+..
			// ..A..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Placement adjacent to existing tile (up)",
			// .....
			// .....
			// ..A..
			// ..+..
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 3, Column: 2}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Placement adjacent to existing tile (left)",
			// .....
			// .....
			// ..A+.
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Placement adjacent to existing tile (right)",
			// .....
			// .....
			// .+A..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 1}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Placement not adjacent to any existing tile",
			// +....
			// .....
			// ..A..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 0, Column: 0}, Tile: board.Tile{Letter: 'B', Score: 3}},
			},
			ExpectedError: ErrValidatorNoAdjacentTiles,
		},
		{
			Name: "Multiple placements with one adjacent to existing tile",
			// +....
			// ..+..
			// ..A..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 0, Column: 0}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.Tile{Letter: 'C', Score: 3}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Multiple placements none adjacent to existing tile",
			// ++...
			// .....
			// ..A..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 0, Column: 0}, Tile: board.Tile{Letter: 'B', Score: 3}},
				{Coordinate: board.Coordinate{Row: 0, Column: 1}, Tile: board.Tile{Letter: 'C', Score: 3}},
			},
			ExpectedError: ErrValidatorNoAdjacentTiles,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := validator.ValidateAdjacentTiles(tt.Placements)
			if !testlib.CompareErrors(err, tt.ExpectedError) {
				t.Errorf("ValidateAdjacentTiles() error = %v; want error: %v", err, tt.ExpectedError)
			}
		})
	}
}

func TestValidator_ValidateCoversStart(t *testing.T) {
	boardString := "..S..\n.....\n..S..\n.....\n....."
	testBoard, err := board.FromString(boardString)
	if err != nil {
		t.Fatalf("Failed to create board from string: %v", err)
	}
	if err := testBoard.SetTile(board.TilePlacement{Coordinate: board.Coordinate{Row: 0, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}}); err != nil {
		t.Fatalf("Failed to set tile on test board: %v", err)
	}

	validator := NewValidator(testBoard)

	tests := []struct {
		Name          string
		Placements    []board.TilePlacement
		ExpectedError error
	}{
		{
			Name: "Placement covers empty start cell",
			// ..A..
			// .....
			// ..+..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Placement with multiple tiles covers start cell",
			// ..A..
			// .....
			// .+++.
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			ExpectedError: nil,
		},
		{
			Name: "Placement does not cover start cell",
			// ..A..
			// .+++.
			// ..S..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 1, Column: 3}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			ExpectedError: ErrValidatorNoStartCoverage,
		},
		{
			Name: "Placement covers not empty start cell",
			// .+++.
			// .....
			// ..S..
			// .....
			// .....
			Placements: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 0, Column: 1}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 0, Column: 2}, Tile: board.Tile{Letter: 'A', Score: 1}},
				{Coordinate: board.Coordinate{Row: 0, Column: 3}, Tile: board.Tile{Letter: 'A', Score: 1}},
			},
			ExpectedError: ErrValidatorNoStartCoverage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			err := validator.ValidateCoversStart(tt.Placements)
			if !testlib.CompareErrors(err, tt.ExpectedError) {
				t.Errorf("ValidateCoversStart() error = %v; want error: %v", err, tt.ExpectedError)
			}
		})
	}
}
