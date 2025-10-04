package common

import "testing"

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
