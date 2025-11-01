package board

import (
	"reflect"
	"testing"
)

func Test_NewWordCell(t *testing.T) {
	a := NewTile('A', 1)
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
	doubleLetter := DoubleLetterEffect()
	tripleLetter := TripleLetterEffect()
	doubleWord := DoubleWordEffect()
	tripleWord := TripleWordEffect()

	tests := []struct {
		name     string
		word     Word
		expected int
	}{
		{
			name: "simple word without effects",
			word: Word{
				Cells: []WordCell{
					{
						Tile:   Tile{Letter: 'A', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'B', Score: 2},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'C', Score: 3},
						Effect: nil,
						Locked: false,
					},
				},
			},
			expected: 6, // 1 + 2 + 3
		},
		{
			name: "simple word without effects and locked cells",
			word: Word{
				Cells: []WordCell{
					{
						Tile:   Tile{Letter: 'A', Score: 1},
						Effect: nil,
						Locked: true,
					},
					{
						Tile:   Tile{Letter: 'B', Score: 2},
						Effect: nil,
						Locked: true,
					},
					{
						Tile:   Tile{Letter: 'C', Score: 3},
						Effect: nil,
						Locked: true,
					},
				},
			},
			expected: 6, // 1 + 2 + 3
		},
		{
			name: "ignore locked word cell effects",
			word: Word{
				Cells: []WordCell{
					{
						Tile:   Tile{Letter: 'A', Score: 1},
						Effect: &doubleLetter,
						Locked: true,
					},
					{
						Tile:   Tile{Letter: 'B', Score: 2},
						Effect: &tripleLetter,
						Locked: true,
					},
					{
						Tile:   Tile{Letter: 'C', Score: 3},
						Effect: &doubleWord,
						Locked: true,
					},
				},
			},
			expected: 6, // 1 + 2 + 3
		},
		{
			name: "use effects of not locked word cells",
			word: Word{
				Cells: []WordCell{
					{
						Tile:   Tile{Letter: 'A', Score: 1},
						Effect: &doubleLetter,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'B', Score: 2},
						Effect: &doubleWord,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'C', Score: 3},
						Effect: &tripleWord,
						Locked: false,
					},
				},
			},
			expected: 42, // ((1 * 2) + 2 + 3) * 2 * 3
		},
		{
			name: "mixed locked and not locked word cells",
			word: Word{
				Cells: []WordCell{
					{
						Tile:   Tile{Letter: 'A', Score: 1},
						Effect: &doubleLetter,
						Locked: true,
					},
					{
						Tile:   Tile{Letter: 'B', Score: 2},
						Effect: &doubleWord,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'C', Score: 3},
						Effect: &tripleWord,
						Locked: false,
					},
				},
			},
			expected: 36, // ((1 + 2 + 3) * 2 * 3)
		},
		{
			name: "bingo",
			word: Word{
				Cells: []WordCell{
					{
						Tile:   Tile{Letter: 'A', Score: 1},
						Effect: nil,
						Locked: true,
					},
					{
						Tile:   Tile{Letter: 'B', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'C', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'D', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'E', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'F', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'G', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   Tile{Letter: 'H', Score: 1},
						Effect: nil,
						Locked: false,
					},
				},
			},
			expected: 58, // 8 * 1 + 50 bingo bonus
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
			word: Word{
				Cells: []WordCell{
					{
						Tile: Tile{Letter: 'A'},
					},
					{
						Tile: Tile{Letter: 'B'},
					},
					{
						Tile: Tile{Letter: 'C'},
					},
				},
			},
			expected: "ABC",
		},
		{
			word: Word{
				Cells: []WordCell{},
			},
			expected: "",
		},
		{
			word: Word{
				Cells: []WordCell{
					{
						Tile: Tile{Letter: 'Ö'},
					},
					{
						Tile: Tile{Letter: 'Ü'},
					},
					{
						Tile: Tile{Letter: 'Ä'},
					},
					{
						Tile: Tile{Letter: 'O'},
					},
					{
						Tile: Tile{Letter: 'U'},
					},
					{
						Tile: Tile{Letter: 'A'},
					},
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
