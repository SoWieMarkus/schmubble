package board

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/tiles"
)

func TestTilePlacement_DeepCopy(t *testing.T) {
	original := TilePlacement{
		Coordinate: Coordinate{Row: 1, Column: 2},
		Tile:       tiles.Tile{Letter: 'A', Score: 1},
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

func TestTilePlacement_EncodeDecode(t *testing.T) {
	tests := []struct {
		name      string
		Placement TilePlacement
	}{
		{
			name: "Normal Tile",
			Placement: TilePlacement{
				Coordinate: Coordinate{Row: 1, Column: 2},
				Tile:       tiles.NewTile('A', 1),
			},
		},
		{
			name: "Joker Tile",
			Placement: TilePlacement{
				Coordinate: Coordinate{Row: 0, Column: 0},
				Tile:       tiles.Joker(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := tt.Placement.Encode()
			var placement TilePlacement
			if err := placement.Decode(encoded); err != nil {
				t.Fatalf("DecodeTilePlacement() returned error: %v", err)
			}
			if !reflect.DeepEqual(placement, tt.Placement) {
				t.Errorf("After Encode and Decode, got %v; want %v", placement, tt.Placement)
			}
		})
	}
}

func Test_DecodeTilePlacement_Invalid(t *testing.T) {
	tests := []struct {
		Name    string
		Encoded string
	}{
		{
			Name:    "Invalid format (too few parts)",
			Encoded: "A_1_0_1",
		},
		{
			Name:    "Invalid format (too many parts)",
			Encoded: "A_1_0_1_extra",
		},
		{
			Name:    "Invalid row (non-integer)",
			Encoded: "A_1_X_1",
		},
		{
			Name:    "Invalid column (non-integer)",
			Encoded: "A_1_0_Y",
		},
		{
			Name:    "Invalid tile (invalid tile encoding)",
			Encoded: "InvalidTile_0_1",
		},
		{
			Name:    "Negative row",
			Encoded: "A_1_-1_1",
		},
		{
			Name:    "Negative column",
			Encoded: "A_1_0_-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Encoded, func(t *testing.T) {
			var decoded TilePlacement
			if err := decoded.Decode(tt.Encoded); err == nil {
				t.Errorf("Expected error for invalid encoded tile placement '%s', got: %v", tt.Encoded, decoded)
			}
		})
	}
}
