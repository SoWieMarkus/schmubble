package game

import (
	"reflect"
	"testing"
)

func TestMove_NewMove(t *testing.T) {
	tests := []struct {
		Name         string
		Tiles        []Placement
		ExpectedMove *Move
		ExpectError  bool
	}{
		{
			Name:         "No placements",
			Tiles:        []Placement{},
			ExpectedMove: nil,
			ExpectError:  true,
		},
		{
			Name: "Too many tiles",
			// 8 tiles, exceeding the maximum of 7
			Tiles:        []Placement{{}, {}, {}, {}, {}, {}, {}, {}},
			ExpectedMove: nil,
			ExpectError:  true,
		},
		{
			Name: "Duplicate placement",
			Tiles: []Placement{
				{Coordinate: Coordinate{Row: 1, Column: 1}}, {Coordinate: Coordinate{Row: 1, Column: 1}},
			},
			ExpectedMove: nil,
			ExpectError:  true,
		},
		{
			Name: "All same row",
			Tiles: []Placement{
				{Coordinate: Coordinate{Row: 1, Column: 1}},
				{Coordinate: Coordinate{Row: 1, Column: 2}},
				{Coordinate: Coordinate{Row: 1, Column: 3}},
			},
			ExpectedMove: &Move{
				TilesToPlace: []Placement{
					{Coordinate: Coordinate{Row: 1, Column: 1}},
					{Coordinate: Coordinate{Row: 1, Column: 2}},
					{Coordinate: Coordinate{Row: 1, Column: 3}},
				},
				Axis: Horizontal(),
			},
			ExpectError: false,
		},
		{
			Name: "Only one tile",
			Tiles: []Placement{
				{Coordinate: Coordinate{Row: 1, Column: 1}},
			},
			ExpectedMove: &Move{
				TilesToPlace: []Placement{
					{Coordinate: Coordinate{Row: 1, Column: 1}},
				},
				Axis: Horizontal(), // Single tile moves are considered horizontal
			},
		},
		{
			Name: "All same column",
			Tiles: []Placement{
				{Coordinate: Coordinate{Row: 1, Column: 1}},
				{Coordinate: Coordinate{Row: 2, Column: 1}},
				{Coordinate: Coordinate{Row: 3, Column: 1}},
			},
			ExpectedMove: &Move{
				TilesToPlace: []Placement{
					{Coordinate: Coordinate{Row: 1, Column: 1}},
					{Coordinate: Coordinate{Row: 2, Column: 1}},
					{Coordinate: Coordinate{Row: 3, Column: 1}},
				},
				Axis: Vertical(),
			},
			ExpectError: false,
		},
		{
			Name: "All same column unordered",
			Tiles: []Placement{
				{Coordinate: Coordinate{Row: 3, Column: 1}},
				{Coordinate: Coordinate{Row: 1, Column: 1}},
				{Coordinate: Coordinate{Row: 2, Column: 1}},
			},
			ExpectedMove: &Move{
				TilesToPlace: []Placement{
					{Coordinate: Coordinate{Row: 1, Column: 1}},
					{Coordinate: Coordinate{Row: 2, Column: 1}},
					{Coordinate: Coordinate{Row: 3, Column: 1}},
				},
				Axis: Vertical(),
			},
			ExpectError: false,
		},
		{
			Name: "Not same row and column",
			Tiles: []Placement{
				{Coordinate: Coordinate{Row: 1, Column: 1}},
				{Coordinate: Coordinate{Row: 2, Column: 2}},
			},
			ExpectedMove: nil,
			ExpectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			move, err := NewMove(tt.Tiles)
			if (err != nil) != tt.ExpectError {
				t.Errorf("NewMove() error = %v, expect error %v", err, tt.ExpectError)
				return
			}
			if err == nil && move == nil {
				t.Errorf("NewMove() = nil move with no error")
			}
			if err != nil && move != nil {
				t.Errorf("NewMove() = non-nil move with error: %v", err)
			}

			if !reflect.DeepEqual(move, tt.ExpectedMove) {
				t.Errorf("NewMove() = %v, want %v", move, tt.ExpectedMove)
			}
		})
	}
}

func TestPlacement_DeepCopy(t *testing.T) {
	original := Placement{
		Coordinate: Coordinate{Row: 1, Column: 2},
		Tile:       Tile{Letter: 'A', Score: 1},
	}

	copy := original.DeepCopy()

	if !reflect.DeepEqual(original, copy) {
		t.Errorf("DeepCopy() = %v, want %v", copy, original)
	}

	// Modify the copy and ensure the original is not affected
	copy.Coordinate.Row = 3
	copy.Tile.Letter = 'B'

	if reflect.DeepEqual(original, copy) {
		t.Errorf("DeepCopy() did not create a true deep copy; original = %v, modified copy = %v", original, copy)
	}
}

func TestHelper_deepCopyPlacements(t *testing.T) {
	originalPlacements := []Placement{
		{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: Tile{Letter: 'A', Score: 1}},
		{Coordinate: Coordinate{Row: 1, Column: 1}, Tile: Tile{Letter: 'B', Score: 3}},
	}

	copiedPlacements := deepCopyPlacements(originalPlacements)

	if !reflect.DeepEqual(originalPlacements, copiedPlacements) {
		t.Errorf("deepCopyPlacements() = %v, want %v", copiedPlacements, originalPlacements)
	}

	// Modify the copied placements
	copiedPlacements[0].Tile.Letter = 'Z'
	copiedPlacements[1].Coordinate.Row += 5
	copiedPlacements[1].Tile.Score = 10
	copiedPlacements[1].Coordinate.Column += 10

	// Ensure the original placements are unchanged
	if reflect.DeepEqual(originalPlacements, copiedPlacements) {
		t.Errorf("Modifying the copied placements affected the original placements")
	}
}
