package game

import (
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/board"
)

type Rack []board.Tile

func NewRack(tiles []board.Tile) Rack {
	return Rack(tiles)
}

// Create a deep copy of the rack
func (r Rack) DeepCopy() Rack {
	copiedTiles := make([]board.Tile, len(r))
	for i, tile := range r {
		copiedTiles[i] = tile.DeepCopy()
	}
	return Rack(copiedTiles)
}

// Get and remove a tile from the rack
func (r *Rack) Pop(tile board.Tile) (*board.Tile, error) {
	for idx, t := range *r {
		if t != tile {
			continue
		}
		// Remove tile from rack
		*r = append((*r)[:idx], (*r)[idx+1:]...)
		return &t, nil
	}
	return nil, fmt.Errorf("tile not found")
}

// Add a tile to the rack
func (r *Rack) Add(tile ...board.Tile) {
	*r = append(*r, tile...)
}

// Encode the rack into a string representation.
// Each tile is encoded and separated by '|'.
func (r *Rack) Encode() string {
	encodedTiles := make([]string, len(*r))
	for i, tile := range *r {
		encodedTiles[i] = tile.Encode()
	}
	return strings.Join(encodedTiles, "|")
}

// Decode a rack from its string representation.
func DecodeRack(encoded string) (Rack, error) {
	if encoded == "" {
		return Rack{}, nil
	}
	tileStrs := strings.Split(encoded, "|")
	tiles := make([]board.Tile, len(tileStrs))
	for i, tileStr := range tileStrs {
		tile, err := board.DecodeTile(tileStr)
		if err != nil {
			return nil, err
		}
		tiles[i] = *tile
	}
	return Rack(tiles), nil
}
