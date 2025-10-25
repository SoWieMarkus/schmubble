package board

import (
	"fmt"
	"math/rand"
	"strings"
)

type Bag struct {
	Tiles []Tile
}

func NewBag(tiles []Tile) *Bag {
	return &Bag{Tiles: tiles}
}

// Create a deep copy of the bag
func (b *Bag) DeepCopy() *Bag {
	copiedTiles := make([]Tile, len(b.Tiles))
	for i, tile := range b.Tiles {
		copiedTiles[i] = tile.DeepCopy()
	}
	return &Bag{Tiles: copiedTiles}
}

// Draw a tile from the bag
func (b *Bag) Draw(amount int) []Tile {
	if len(b.Tiles) == 0 {
		return []Tile{}
	}
	if amount > len(b.Tiles) {
		amount = len(b.Tiles)
	}
	tiles := b.Tiles[:amount]
	b.Tiles = b.Tiles[amount:]
	return tiles
}

func (b *Bag) Shuffle(seed int64) {
	rand := rand.New(rand.NewSource(seed))

	for i := len(b.Tiles) - 1; i > 0; i-- {
		// Generate a random index between 0 and i (inclusive)
		j := rand.Intn(i + 1)
		b.Tiles[i], b.Tiles[j] = b.Tiles[j], b.Tiles[i]
	}
}

func (b *Bag) Count() int {
	return len(b.Tiles)
}

func (b *Bag) Exchange(tiles []Tile) ([]Tile, error) {
	if len(tiles) > len(b.Tiles) {
		return nil, fmt.Errorf("not enough tiles in bag to exchange")
	}
	exchangedTiles := make([]Tile, len(tiles))
	copy(exchangedTiles, tiles)
	b.Tiles = append(b.Tiles, exchangedTiles...)
	return exchangedTiles, nil
}

func (b *Bag) Encode() string {
	encodedTiles := make([]string, len(b.Tiles))
	for i, tile := range b.Tiles {
		encodedTiles[i] = tile.Encode()
	}
	return strings.Join(encodedTiles, "|")
}

func DecodeBag(encoded string) (*Bag, error) {
	if encoded == "" {
		return &Bag{Tiles: []Tile{}}, nil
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
	return &Bag{Tiles: tiles}, nil
}
