package game

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/board"
)

// Collection of tiles remaining to be drawn
type Bag []board.Tile

// Create a new bag with the given tiles
func NewBag(tiles []board.Tile) Bag {
	return Bag(tiles)
}

// Create a deep copy of the bag
func (b Bag) DeepCopy() Bag {
	copiedTiles := make([]board.Tile, len(b))
	for i, tile := range b {
		copiedTiles[i] = tile.DeepCopy()
	}
	return Bag(copiedTiles)
}

// Draw a tile from the bag
func (b *Bag) Draw(amount int) []board.Tile {
	if len(*b) == 0 {
		return []board.Tile{}
	}
	if amount > len(*b) {
		amount = len(*b)
	}
	tiles := (*b)[:amount]
	*b = (*b)[amount:]
	return tiles
}

// Shuffle the tiles in the bag using the given seed
func (b *Bag) Shuffle(seed int64) {
	rand := rand.New(rand.NewSource(seed))

	for i := len(*b) - 1; i > 0; i-- {
		// Generate a random index between 0 and i (inclusive)
		j := rand.Intn(i + 1)
		(*b)[i], (*b)[j] = (*b)[j], (*b)[i]
	}
}

// Get the number of tiles in the bag
func (b *Bag) Count() int {
	return len(*b)
}

// Exchange tiles in the bag with the given tiles
func (b *Bag) Exchange(tiles []board.Tile) ([]board.Tile, error) {
	if len(tiles) > len(*b) {
		return nil, fmt.Errorf("not enough tiles in bag to exchange")
	}
	exchangedTiles := b.Draw(len(tiles))
	*b = append(*b, tiles...)
	return exchangedTiles, nil
}

// Encode the bag into a string representation. The tile encodings are separated by '|'.
func (b *Bag) Encode() string {
	encodedTiles := make([]string, len(*b))
	for i, tile := range *b {
		encodedTiles[i] = tile.Encode()
	}
	return strings.Join(encodedTiles, "|")
}

// Decode a bag from its string representation.
func DecodeBag(encoded string) (*Bag, error) {
	if encoded == "" {
		return nil, nil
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
	bag := NewBag(tiles)
	return &bag, nil
}
