package board

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/tiles"
)

func TestResult_NewResult(t *testing.T) {
	mainWord := Word{
		{
			Tile: tiles.Tile{
				Letter: 'A',
				Score:  1,
			},
			Effect: nil,
			Locked: false,
		},
		{
			Tile: tiles.Tile{
				Letter: 'B',
				Score:  3,
			},
			Effect: &DoubleWordEffect,
			Locked: false,
		},
	}

	adjacentWords := []Word{
		{
			{
				Tile: tiles.Tile{
					Letter: 'B',
					Score:  3,
				},
				Effect: &DoubleWordEffect,
				Locked: false,
			},
			{
				Tile: tiles.Tile{
					Letter: 'C',
					Score:  3,
				},
				Effect: &TripleLetterEffect,
				Locked: true,
			},
		},
		{
			{
				Tile: tiles.Tile{
					Letter: 'A',
					Score:  1,
				},
				Effect: nil,
				Locked: false,
			},
			{
				Tile: tiles.Tile{
					Letter: 'C',
					Score:  3,
				},
				Effect: &TripleLetterEffect,
				Locked: true,
			},
		},
	}

	result := NewResult(mainWord, adjacentWords)
	// Main word + adjacent words score calculation:
	expectedScore := (1+3)*2 + (3+3)*2 + (1 + 3)

	if result.Score != expectedScore {
		t.Errorf("Expected score %d, got %d", expectedScore, result.Score)
	}

	if !reflect.DeepEqual(mainWord, result.MainWord) {
		t.Errorf("Expected main word %+v, got %+v", mainWord, result.MainWord)
	}
	if !reflect.DeepEqual(adjacentWords, result.AdjacentWords) {
		t.Errorf("Expected adjacent words %+v, got %+v", adjacentWords, result.AdjacentWords)
	}
}
