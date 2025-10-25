package board

import (
	"reflect"
	"testing"
)

func TestTile_NewTile(t *testing.T) {
	tile := NewTile('A', 1)
	expected := Tile{Letter: 'A', Score: 1, IsJoker: false}
	if tile != expected {
		t.Errorf("NewTile('A', 1) = %v; want %v", tile, expected)
	}
}

func TestTile_Joker(t *testing.T) {
	tile := Joker()
	expected := Tile{Letter: JokerTileLetter, Score: 0, IsJoker: true}
	if tile != expected {
		t.Errorf("Joker() = %v; want %v", tile, expected)
	}
}

func TestTile_DeepCopy(t *testing.T) {
	tests := []struct {
		Name     string
		Tile     Tile
		expected Tile
	}{
		{
			Name:     "Regular tile",
			Tile:     Tile{Letter: 'A', Score: 1, IsJoker: false},
			expected: Tile{Letter: 'A', Score: 1, IsJoker: false},
		},
		{
			Name:     "Joker tile",
			Tile:     Tile{Letter: JokerTileLetter, Score: 0, IsJoker: true},
			expected: Tile{Letter: JokerTileLetter, Score: 0, IsJoker: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			copied := tt.Tile.DeepCopy()
			if copied != tt.expected {
				t.Errorf("DeepCopy() = %v; want %v", copied, tt.expected)
			}

			// Modify the copy and ensure the original is unchanged
			copied.Letter = 'Z'
			if copied.Letter == tt.Tile.Letter {
				t.Errorf("Modifying the copy affected the original. Original: %v, Copied: %v", tt.Tile, copied)
			}
		})
	}
}

func TestTilePlacement_DeepCopy(t *testing.T) {
	original := TilePlacement{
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

func TestTilePlacement_EncodeDecode(t *testing.T) {
	tests := []struct {
		name      string
		Placement TilePlacement
	}{
		{
			name: "Normal Tile",
			Placement: TilePlacement{
				Coordinate: Coordinate{Row: 1, Column: 2},
				Tile:       NewTile('A', 1),
			},
		},
		{
			name: "Joker Tile",
			Placement: TilePlacement{
				Coordinate: Coordinate{Row: 0, Column: 0},
				Tile:       Joker(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := tt.Placement.Encode()
			decoded, err := DecodeTilePlacement(encoded)
			if err != nil {
				t.Fatalf("DecodeTilePlacement() returned error: %v", err)
			}
			if !reflect.DeepEqual(*decoded, tt.Placement) {
				t.Errorf("After Encode and Decode, got %v; want %v", *decoded, tt.Placement)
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
			decoded, err := DecodeTilePlacement(tt.Encoded)
			if err == nil {
				t.Errorf("Expected error for invalid encoded tile placement '%s', got: %v", tt.Encoded, decoded)
			}
			if decoded != nil {
				t.Errorf("Expected nil decoded tile placement for invalid input '%s', got: %v", tt.Encoded, decoded)
			}
		})
	}
}

func TestTile_EncodeDecode(t *testing.T) {
	tests := []struct {
		name string
		Tile Tile
	}{
		{name: "Normal Tile", Tile: NewTile('A', 1)},
		{name: "Joker Tile", Tile: Joker()},
		{name: "Z Tile", Tile: Tile{Letter: 'Z', Score: 10, IsJoker: false}},
		{name: "Q Tile", Tile: Tile{Letter: 'Q', Score: 0, IsJoker: true}},
		{name: "Ä Tile", Tile: Tile{Letter: 'Ä', Score: 1, IsJoker: true}},
		{name: "Ö Tile", Tile: Tile{Letter: 'Ö', Score: 1, IsJoker: true}},
		{name: "Ü Tile", Tile: Tile{Letter: 'Ü', Score: 1, IsJoker: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := tt.Tile.Encode()
			decoded, err := DecodeTile(encoded)
			if err != nil {
				t.Errorf("DecodeTile() returned error: %v", err)
				return
			}
			if !reflect.DeepEqual(*decoded, tt.Tile) {
				t.Errorf("Encode/Decode mismatch: got %v, want %v", *decoded, tt.Tile)
			}
		})
	}
}

func Test_DecodeTile_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		Encoded string
	}{
		{
			name:    "Invalid format (too few parts)",
			Encoded: "C",
		},
		{
			name:    "Invalid format (too many parts)",
			Encoded: "D_2_extra_part",
		},
		{
			name:    "Invalid score (non-integer)",
			Encoded: "E_two",
		},
		{
			name:    "Invalid joker (non-integer)",
			Encoded: "A_1_@",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tile, err := DecodeTile(tt.Encoded)
			if err == nil {
				t.Errorf("Expected error for invalid encoded tile '%s', got tile: %v", tt.Encoded, tile)
			}
			if tile != nil {
				t.Errorf("Expected nil tile for invalid encoded tile '%s', got: %v", tt.Encoded, tile)
			}
		})
	}
}
