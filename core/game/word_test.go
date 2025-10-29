package game

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
)

func Test_NewWordCell(t *testing.T) {
	a := board.NewTile('A', 1)
	effect := &board.Effect{CharacterMultiplier: 2, WordMultiplier: 3}
	cell := board.NewCell(0, 0, effect)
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
	doubleLetter := board.DoubleLetterEffect()
	tripleLetter := board.TripleLetterEffect()
	doubleWord := board.DoubleWordEffect()
	tripleWord := board.TripleWordEffect()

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
						Tile:   board.Tile{Letter: 'A', Score: 1},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   board.Tile{Letter: 'B', Score: 2},
						Effect: nil,
						Locked: false,
					},
					{
						Tile:   board.Tile{Letter: 'C', Score: 3},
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
						Tile:   board.Tile{Letter: 'A', Score: 1},
						Effect: nil,
						Locked: true,
					},
					{
						Tile:   board.Tile{Letter: 'B', Score: 2},
						Effect: nil,
						Locked: true,
					},
					{
						Tile:   board.Tile{Letter: 'C', Score: 3},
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
						Tile:   board.Tile{Letter: 'A', Score: 1},
						Effect: &doubleLetter,
						Locked: true,
					},
					{
						Tile:   board.Tile{Letter: 'B', Score: 2},
						Effect: &tripleLetter,
						Locked: true,
					},
					{
						Tile:   board.Tile{Letter: 'C', Score: 3},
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
						Tile:   board.Tile{Letter: 'A', Score: 1},
						Effect: &doubleLetter,
						Locked: false,
					},
					{
						Tile:   board.Tile{Letter: 'B', Score: 2},
						Effect: &doubleWord,
						Locked: false,
					},
					{
						Tile:   board.Tile{Letter: 'C', Score: 3},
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
						Tile:   board.Tile{Letter: 'A', Score: 1},
						Effect: &doubleLetter,
						Locked: true,
					},
					{
						Tile:   board.Tile{Letter: 'B', Score: 2},
						Effect: &doubleWord,
						Locked: false,
					},
					{
						Tile:   board.Tile{Letter: 'C', Score: 3},
						Effect: &tripleWord,
						Locked: false,
					},
				},
			},
			expected: 36, // ((1 + 2 + 3) * 2 * 3)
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
