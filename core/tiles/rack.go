package tiles

import (
	"fmt"
)

type Rack []Tile

// Create a deep copy of the rack
func (r Rack) DeepCopy() Rack {
	copiedTiles := make([]Tile, len(r))
	for i, tile := range r {
		copiedTiles[i] = tile.DeepCopy()
	}
	return Rack(copiedTiles)
}

// Get and remove a tile from the rack
func (r *Rack) Pop(tile Tile) (*Tile, error) {
	for idx, t := range *r {
		if t != tile {
			continue
		}
		removedTile := t

		// Remove tile from rack
		newRack := make(Rack, 0, len(*r)-1)
		newRack = append(newRack, (*r)[:idx]...)
		newRack = append(newRack, (*r)[idx+1:]...)
		*r = newRack
		return &removedTile, nil
	}
	return nil, fmt.Errorf("tile not found")
}

// Add a tile to the rack
func (r *Rack) Add(tile ...Tile) {
	*r = append(*r, tile...)
}

// Encode the rack into a string representation.
// Each tile is encoded and separated by '|'.
func (r Rack) Encode() string {
	return EncodeTiles(r)
}

// Decode a rack from its string representation.
func DecodeRack(encoded string) (Rack, error) {
	tiles, err := DecodeTiles(encoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode rack: %v", err)
	}
	return Rack(tiles), nil
}
