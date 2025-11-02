package board

import "github.com/SoWieMarkus/schmubble/core/tiles"

// Represents a cell of the game board
type Cell struct {
	// Row and column of the cell on the board
	Coordinate Coordinate
	// Current tile in the cell, nil if empty
	Tile *tiles.Tile
	// Special effect of the cell, nil if none
	Effect *Effect
}

// Create a new cell with given row, column, and effect
func NewCell(row, column int, effect *Effect) *Cell {
	return &Cell{
		Coordinate: Coordinate{Row: row, Column: column},
		Tile:       nil,
		Effect:     effect,
	}
}

// Check if there is a tile in the cell
func (c Cell) IsEmpty() bool {
	return c.Tile == nil
}

// DeepCopy creates a deep copy of the Cell struct.
func (c Cell) DeepCopy() Cell {
	var effectCopy *Effect
	if c.Effect != nil {
		copiedEffect := c.Effect.DeepCopy()
		effectCopy = &copiedEffect
	}

	var tileCopy *tiles.Tile
	if c.Tile != nil {
		copiedTile := c.Tile.DeepCopy()
		tileCopy = &copiedTile
	}

	return Cell{
		Coordinate: c.Coordinate.DeepCopy(),
		Tile:       tileCopy,
		Effect:     effectCopy,
	}
}
