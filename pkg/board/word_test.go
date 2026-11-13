package board

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func Test_NewWordCell(t *testing.T) {
	a := tiles.NewTile('A', 1)
	effect := &Effect{CharacterMultiplier: 2, WordMultiplier: 3}
	cell := NewCell(0, 0, effect)
	cell.Tile = &a

	wordCell := NewWordCell(*cell, true)

	if wordCell.Coordinate != cell.Coordinate {
		t.Fatalf("Expected coordinate %v, got %v", cell.Coordinate, wordCell.Coordinate)
	}
	if !reflect.DeepEqual(wordCell.Tile, *cell.Tile) {
		t.Fatalf("Expected tile %v, got %v", *cell.Tile, wordCell.Tile)
	}
	if !reflect.DeepEqual(wordCell.Effect, cell.Effect) {
		t.Fatalf("Expected effect %v, got %v", cell.Effect, wordCell.Effect)
	}
	if wordCell.Locked != true {
		t.Fatalf("Expected locked to be true, got %v", wordCell.Locked)
	}
}

func TestWord_Score(t *testing.T) {
	tests := []struct {
		name     string
		word     Word
		expected int
	}{
		{
			name: "simple word without effects",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 2},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 3},
					Effect: nil,
					Locked: false,
				},
			},

			expected: 6, // 1 + 2 + 3
		},
		{
			name: "simple word without effects and locked cells",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: nil,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 2},
					Effect: nil,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 3},
					Effect: nil,
					Locked: true,
				},
			},

			expected: 6, // 1 + 2 + 3
		},
		{
			name: "ignore locked word cell effects",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: &DoubleLetterEffect,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 2},
					Effect: &TripleLetterEffect,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 3},
					Effect: &DoubleWordEffect,
					Locked: true,
				},
			},

			expected: 6, // 1 + 2 + 3
		},
		{
			name: "use effects of not locked word cells",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: &DoubleLetterEffect,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 2},
					Effect: &DoubleWordEffect,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 3},
					Effect: &TripleWordEffect,
					Locked: false,
				},
			},

			expected: 42, // ((1 * 2) + 2 + 3) * 2 * 3
		},
		{
			name: "mixed locked and not locked word cells",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: &DoubleLetterEffect,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 2},
					Effect: &DoubleWordEffect,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 3},
					Effect: &TripleWordEffect,
					Locked: false,
				},
			},

			expected: 36, // ((1 + 2 + 3) * 2 * 3)
		},
		{
			name: "bingo",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: nil,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'D', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'E', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'F', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'G', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'H', Score: 1},
					Effect: nil,
					Locked: false,
				},
			},
			expected: 58, // 8 * 1 + 50 bingo bonus
		},
		{
			name: "bingo is not multiplied by word multiplier",
			word: []WordCell{
				{
					Tile:   tiles.Tile{Letter: 'A', Score: 1},
					Effect: nil,
					Locked: true,
				},
				{
					Tile:   tiles.Tile{Letter: 'B', Score: 1},
					Effect: &DoubleWordEffect,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'C', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'D', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'E', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'F', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'G', Score: 1},
					Effect: nil,
					Locked: false,
				},
				{
					Tile:   tiles.Tile{Letter: 'H', Score: 1},
					Effect: nil,
					Locked: false,
				},
			},
			expected: 66, // 8 * 1 * 2 + 50 bingo bonus
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := tt.word.Score()
			if score != tt.expected {
				t.Errorf("Expected score %d, got %d", tt.expected, score)
			}
		})
	}
}

func TestWord_String(t *testing.T) {
	tests := []struct {
		word     Word
		expected string
	}{
		{
			word: []WordCell{
				{
					Tile: tiles.Tile{Letter: 'A'},
				},
				{
					Tile: tiles.Tile{Letter: 'B'},
				},
				{
					Tile: tiles.Tile{Letter: 'C'},
				},
			},

			expected: "ABC",
		},
		{
			word:     []WordCell{},
			expected: "",
		},
		{
			word: []WordCell{
				{
					Tile: tiles.Tile{Letter: 'Ö'},
				},
				{
					Tile: tiles.Tile{Letter: 'Ü'},
				},
				{
					Tile: tiles.Tile{Letter: 'Ä'},
				},
				{
					Tile: tiles.Tile{Letter: 'O'},
				},
				{
					Tile: tiles.Tile{Letter: 'U'},
				},
				{
					Tile: tiles.Tile{Letter: 'A'},
				},
			},

			expected: "ÖÜÄOUA",
		},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			asString := tt.word.String()
			if asString != tt.expected {
				t.Errorf("Expected string %q, got %q", tt.expected, asString)
			}
		})
	}
}
