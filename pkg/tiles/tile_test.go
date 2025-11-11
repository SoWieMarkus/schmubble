package tiles

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/language"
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

			var tile Tile
			if err := tile.Decode(encoded); err != nil {
				t.Fatalf("DecodeTile() returned error: %v", err)
			}
			if !reflect.DeepEqual(tile, tt.Tile) {
				t.Errorf("Encode/Decode mismatch: got %v, want %v", tile, tt.Tile)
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
			var tile Tile
			if err := tile.Decode(tt.Encoded); err == nil {
				t.Errorf("Expected error for invalid encoded tile '%s', got tile: %v", tt.Encoded, tile)
			}
		})
	}
}

func Test_GetPossibleJokerTiles(t *testing.T) {
	language := language.Language{
		Alphabet: []rune{'A', 'B', 'C', 'D', 'E', 'Ö', 'Ü', 'Ä'},
	}

	tiles := GetPossibleJokerTiles(&language)

	if len(tiles) != len(language.Alphabet) {
		t.Errorf("Expected %d possible joker tiles, got %d", len(language.Alphabet), len(tiles))
	}

	expected := []Tile{
		{Letter: 'A', Score: 0, IsJoker: true},
		{Letter: 'B', Score: 0, IsJoker: true},
		{Letter: 'C', Score: 0, IsJoker: true},
		{Letter: 'D', Score: 0, IsJoker: true},
		{Letter: 'E', Score: 0, IsJoker: true},
		{Letter: 'Ö', Score: 0, IsJoker: true},
		{Letter: 'Ü', Score: 0, IsJoker: true},
		{Letter: 'Ä', Score: 0, IsJoker: true},
	}
	if !reflect.DeepEqual(tiles, expected) {
		t.Errorf("Expected tiles %v, got %v", expected, tiles)
	}
}

func TestTile_MarshalJSON_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		Tile     Tile
		expected string
	}{
		{
			name:     "Regular tile",
			Tile:     Tile{Letter: 'A', Score: 1, IsJoker: false},
			expected: `{"letter":"A","score":1,"isJoker":false}`,
		},
		{
			name:     "Joker tile",
			Tile:     Tile{Letter: JokerTileLetter, Score: 0, IsJoker: true},
			expected: `{"letter":"*","score":0,"isJoker":true}`,
		},
		{
			name:     "Ä tile",
			Tile:     Tile{Letter: 'Ä', Score: 10, IsJoker: true},
			expected: `{"letter":"Ä","score":10,"isJoker":true}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := tt.Tile.MarshalJSON()
			if err != nil {
				t.Fatalf("MarshalJSON() returned error: %v", err)
			}
			if string(data) != tt.expected {
				t.Errorf("MarshalJSON() = %s; want %s", data, tt.expected)
			}
			// Test UnmarshalJSON
			var tile Tile
			if err := tile.UnmarshalJSON(data); err != nil {
				t.Fatalf("UnmarshalJSON() returned error: %v", err)
			}
			if !reflect.DeepEqual(tile, tt.Tile) {
				t.Errorf("UnmarshalJSON() = %v; want %v", tile, tt.Tile)
			}
		})
	}
}
