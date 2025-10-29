package game

import (
	"reflect"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
)

func TestRack_DeepCopy(t *testing.T) {
	original := NewRack([]board.Tile{
		board.NewTile('A', 1),
		board.Joker(),
		board.NewTile('B', 3),
	})
	copy := original.DeepCopy()

	if !reflect.DeepEqual(original, copy) {
		t.Errorf("DeepCopy() = %v, want %v", copy, original)
	}

	// Modify the copy and ensure the original is not affected
	copy[0] = board.NewTile('C', 4)

	if reflect.DeepEqual(original, copy) {
		t.Errorf("DeepCopy() did not create a true deep copy; original = %v, modified copy = %v", original, copy)
	}
}
func TestRack_EncodeDecode(t *testing.T) {
	tests := []struct {
		name string
		Rack Rack
	}{
		{
			name: "Full Rack",
			Rack: NewRack([]board.Tile{
				board.NewTile('A', 1),
				board.Joker(),
				board.NewTile('B', 3),
			}),
		},
		{
			name: "Empty Rack",
			Rack: NewRack([]board.Tile{}),
		},
		{
			name: "Two Jokers",
			Rack: NewRack([]board.Tile{board.Joker(), board.Joker()}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := tt.Rack.Encode()
			decoded, err := DecodeRack(encoded)
			if err != nil {
				t.Fatalf("DecodeRack() returned error: %v", err)
			}
			if !reflect.DeepEqual(decoded, tt.Rack) {
				t.Errorf("After Encode and Decode, got %v; want %v", decoded, tt.Rack)
			}
		})
	}
}

func Test_DecodeRack_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		Encoded string
	}{
		{
			name:    "Invalid Tile in Encoding",
			Encoded: "JOKER",
		},
		{
			name:    "Invalid Tile in Encoding",
			Encoded: "||",
		},
		{
			name:    "Invalid Tile in Encoding",
			Encoded: "fadshfksjdghjsd",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rack, err := DecodeRack(tt.Encoded)
			if err == nil {
				t.Errorf("DecodeRack() expected error for invalid encoding, got rack %v", rack)
			}
			if rack != nil {
				t.Errorf("DecodeRack() expected nil rack on error, got %v", rack)
			}
		})
	}
}

func TestRack_Add(t *testing.T) {
	a := board.NewTile('A', 1)
	j := board.Joker()

	rack := NewRack([]board.Tile{})
	rack.Add(a, j)
	if len(rack) != 2 {
		t.Errorf("Add() failed, expected count 2, got %d", len(rack))
	}

	if rack[0] != a {
		t.Errorf("Add() failed, expected first tile %v, got %v", a, rack[0])
	}
	if rack[1] != j {
		t.Errorf("Add() failed, expected second tile %v, got %v", j, rack[1])
	}

}

func TestRack_Pop(t *testing.T) {
	a := board.NewTile('A', 1)
	aDuplicate := board.NewTile('A', 1)
	aDifferentScore := board.NewTile('A', 3)
	j := board.Joker()
	nonExistent := board.NewTile('Z', 10)
	rack := NewRack([]board.Tile{a, aDuplicate, aDifferentScore, j})

	if tile, err := rack.Pop(nonExistent); err == nil {
		t.Errorf("Pop() failed, expected error for non-existent tile %v, got tile %v", nonExistent, tile)
	}

	expectedLength := len(rack)

	// Pop first 'A' tile
	if tile, err := rack.Pop(a); err != nil || *tile != a {
		t.Errorf("Pop() failed, expected to find tile %v, got %v with error %v", a, tile, err)
	}
	expectedLength--
	if len(rack) != expectedLength {
		t.Errorf("Pop() failed, expected rack to have %d tiles, got %v", expectedLength, rack)
	}

	// Check that aDuplicate and aDifferentScore is still in the rack
	if !slices.Contains(rack, aDuplicate) {
		t.Errorf("Pop() failed, expected rack to still contain tile %v, got %v", aDuplicate, rack)
	}
	if !slices.Contains(rack, aDifferentScore) {
		t.Errorf("Pop() failed, expected rack to still contain tile %v, got %v", aDifferentScore, rack)
	}

	// Pop Joker tile
	if tile, err := rack.Pop(j); err != nil || *tile != j {
		t.Errorf("Pop() failed, expected to find tile %v, got %v with error %v", j, tile, err)
	}

	expectedLength--
	if len(rack) != expectedLength {
		t.Errorf("Pop() failed, expected rack to have %d tiles, got %v", expectedLength, rack)
	}
	if !slices.Contains(rack, aDuplicate) {
		t.Errorf("Pop() failed, expected rack to still contain tile %v, got %v", aDuplicate, rack)
	}
	if !slices.Contains(rack, aDifferentScore) {
		t.Errorf("Pop() failed, expected rack to still contain tile %v, got %v", aDifferentScore, rack)
	}
	if slices.Contains(rack, j) {
		t.Errorf("Pop() failed, expected rack to not contain tile %v, got %v", j, rack)
	}
}
