package common

import (
	"reflect"
	"testing"
)

func TestCell_NewCell(t *testing.T) {
	exampleEffect := DoubleLetterEffect()
	tests := []struct {
		Name     string
		Row      int
		Column   int
		Effect   *Effect
		expected *Cell
	}{
		{
			Name:     "Cell with DoubleLetterEffect",
			Row:      0,
			Column:   0,
			Effect:   &exampleEffect,
			expected: &Cell{Row: 0, Column: 0, Tile: nil, IsLocked: false, Effect: &exampleEffect},
		},
		{
			Name:     "Cell with no effect",
			Row:      1,
			Column:   1,
			Effect:   nil,
			expected: &Cell{Row: 1, Column: 1, Tile: nil, IsLocked: false, Effect: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			cell := NewCell(tt.Row, tt.Column, tt.Effect)
			if !reflect.DeepEqual(cell, tt.expected) {
				t.Errorf("NewCell(%d, %d, %v) = %v; want %v", tt.Row, tt.Column, tt.Effect, cell, tt.expected)
			}
		})
	}
}

func TestCell_IsEmpty(t *testing.T) {
	exampleTile := Tile{Letter: 'A', Score: 1}
	tests := []struct {
		Name     string
		Cell     *Cell
		expected bool
	}{
		{
			Name:     "Empty cell",
			Cell:     &Cell{Row: 0, Column: 0, Tile: nil, IsLocked: false, Effect: nil},
			expected: true,
		},
		{
			Name:     "Cell with tile",
			Cell:     &Cell{Row: 1, Column: 1, Tile: &exampleTile, IsLocked: false, Effect: nil},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			result := tt.Cell.IsEmpty()
			if result != tt.expected {
				t.Errorf("IsEmpty() = %v; want %v", result, tt.expected)
			}
		})
	}
}

func TestCell_DeepCopy(t *testing.T) {
	exampleEffect := DoubleWordEffect()
	exampleTile := Tile{Letter: 'B', Score: 3}
	tests := []struct {
		Name     string
		Cell     *Cell
		expected *Cell
	}{
		{
			Name:     "Cell with effect and tile",
			Cell:     &Cell{Row: 2, Column: 2, Tile: &exampleTile, IsLocked: true, Effect: &exampleEffect},
			expected: &Cell{Row: 2, Column: 2, Tile: &Tile{Letter: 'B', Score: 3}, IsLocked: true, Effect: &Effect{CharacterMultiplier: 1, WordMultiplier: 2}},
		},
		{
			Name:     "Empty cell with no effect",
			Cell:     &Cell{Row: 3, Column: 3, Tile: nil, IsLocked: false, Effect: nil},
			expected: &Cell{Row: 3, Column: 3, Tile: nil, IsLocked: false, Effect: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			copied := tt.Cell.DeepCopy()
			if !reflect.DeepEqual(copied, tt.expected) {
				t.Errorf("DeepCopy() = %v; want %v", copied, tt.expected)
			}

			// Modify the copy and ensure the original is unchanged
			if copied.Tile != nil {
				copied.Tile.Letter = 'Z'
			}
			if copied.Effect != nil {
				copied.Effect.WordMultiplier = 5
			}
			copied.IsLocked = !copied.IsLocked

			if reflect.DeepEqual(copied, tt.Cell) {
				t.Errorf("Modifying the copy affected the original cell")
			}
		})
	}
}
