package board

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
			expected: &Cell{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: nil, Effect: &exampleEffect},
		},
		{
			Name:     "Cell with no effect",
			Row:      1,
			Column:   1,
			Effect:   nil,
			expected: &Cell{Coordinate: Coordinate{Row: 1, Column: 1}, Tile: nil, Effect: nil},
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
			Cell:     &Cell{Coordinate: Coordinate{Row: 0, Column: 0}, Tile: nil, Effect: nil},
			expected: true,
		},
		{
			Name:     "Cell with tile",
			Cell:     &Cell{Coordinate: Coordinate{Row: 1, Column: 1}, Tile: &exampleTile, Effect: nil},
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
		Cell     Cell
		expected Cell
	}{
		{
			Name:     "Cell with effect and tile",
			Cell:     Cell{Coordinate: Coordinate{Row: 2, Column: 2}, Tile: &exampleTile, Effect: &exampleEffect},
			expected: Cell{Coordinate: Coordinate{Row: 2, Column: 2}, Tile: &Tile{Letter: 'B', Score: 3}, Effect: &Effect{Type: EffectTypeDoubleWord, CharacterMultiplier: 1, WordMultiplier: 2}},
		},
		{
			Name:     "Empty cell with no effect",
			Cell:     Cell{Coordinate: Coordinate{Row: 3, Column: 3}, Tile: nil, Effect: nil},
			expected: Cell{Coordinate: Coordinate{Row: 3, Column: 3}, Tile: nil, Effect: nil},
		},
		{
			Name:     "Cell with locked status",
			Cell:     Cell{Coordinate: Coordinate{Row: 3, Column: 3}, Tile: nil, Effect: nil, IsLocked: true},
			expected: Cell{Coordinate: Coordinate{Row: 3, Column: 3}, Tile: nil, Effect: nil, IsLocked: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			copied := tt.Cell.DeepCopy()
			if !reflect.DeepEqual(copied, tt.expected) {
				t.Errorf("DeepCopy() = %v; want %v", copied, tt.expected)
			}

			// Modify the copy and ensure the original is unchanged
			copied.Tile = &Tile{Letter: 'Z', Score: 10}
			if reflect.DeepEqual(copied, tt.Cell) {
				t.Errorf("Modifying the copy affected the original cell")
			}

			copied.Effect = &Effect{CharacterMultiplier: 5, WordMultiplier: 5}
			if reflect.DeepEqual(copied, tt.Cell) {
				t.Errorf("Modifying the copy affected the original cell")
			}
			copied.Coordinate.Row = 99
			if reflect.DeepEqual(copied, tt.Cell) {
				t.Errorf("Modifying the copy affected the original cell")
			}
		})
	}
}
