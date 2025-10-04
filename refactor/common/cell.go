package common

type Cell struct {
	// Row index of the cell
	Row int
	// Column index of the cell
	Column int
	// Current tile in the cell, nil if empty
	Tile *Tile
	// Whether the cell is locked (cannot be changed)
	IsLocked bool
	// Special effect of the cell, nil if none
	Effect *Effect
}

// Create a new cell with given row, column, and effect
func NewCell(row, column int, effect *Effect) *Cell {
	return &Cell{
		Row:      row,
		Column:   column,
		Tile:     nil,
		IsLocked: false,
		Effect:   effect,
	}
}

// Check if there is a tile in the cell
// This does not check if the cell is locked, just if there is a tile present
func (c *Cell) IsEmpty() bool {
	return c.Tile == nil
}

// DeepCopy creates a deep copy of the Cell struct.
func (c *Cell) DeepCopy() *Cell {
	var effectCopy *Effect
	if c.Effect != nil {
		copiedEffect := c.Effect.DeepCopy()
		effectCopy = &copiedEffect
	}

	var tileCopy *Tile
	if c.Tile != nil {
		copiedTile := c.Tile.DeepCopy()
		tileCopy = &copiedTile
	}

	return &Cell{
		Row:      c.Row,
		Column:   c.Column,
		Tile:     tileCopy,
		IsLocked: c.IsLocked,
		Effect:   effectCopy,
	}
}
