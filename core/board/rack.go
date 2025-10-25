package board

import (
	"fmt"
	"strings"
)

type Rack struct {
	Tiles []Tile
}

func NewRack(tiles []Tile) *Rack {
	return &Rack{Tiles: tiles}
}

// Create a deep copy of the rack
func (r *Rack) DeepCopy() *Rack {
	copiedTiles := make([]Tile, len(r.Tiles))
	for i, tile := range r.Tiles {
		copiedTiles[i] = tile.DeepCopy()
	}
	return &Rack{Tiles: copiedTiles}
}

// Get and remove a tile from the rack
func (r *Rack) Pop(tile Tile) (*Tile, error) {
	for idx, t := range r.Tiles {
		if t != tile {
			continue
		}
		// Remove tile from rack
		r.Tiles = append(r.Tiles[:idx], r.Tiles[idx+1:]...)
		return &t, nil
	}
	return nil, fmt.Errorf("tile not found")
}

// Add a tile to the rack
func (r *Rack) Add(tile ...Tile) {
	r.Tiles = append(r.Tiles, tile...)
}

// Get the number of tiles in the rack
func (r *Rack) Count() int {
	return len(r.Tiles)
}

// Encode the rack into a string representation.
// Each tile is encoded and separated by '|'.
func (r *Rack) Encode() string {
	encodedTiles := make([]string, len(r.Tiles))
	for i, tile := range r.Tiles {
		encodedTiles[i] = tile.Encode()
	}
	return strings.Join(encodedTiles, "|")
}

// Decode a rack from its string representation.
func DecodeRack(encoded string) (*Rack, error) {
	if encoded == "" {
		return &Rack{Tiles: []Tile{}}, nil
	}
	tileStrs := strings.Split(encoded, "|")
	tiles := make([]Tile, len(tileStrs))
	for i, tileStr := range tileStrs {
		tile, err := DecodeTile(tileStr)
		if err != nil {
			return nil, err
		}
		tiles[i] = *tile
	}
	return &Rack{Tiles: tiles}, nil
}
