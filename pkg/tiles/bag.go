package tiles

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"

	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// Collection of tiles remaining to be drawn
type Bag []Tile

// NewBagFromLanguage fills a bag with every tile of the language: the
// letters in ascending order, then the jokers. The order does not depend on
// map iteration, so shuffling with the same seed always gives the same bag.
func NewBagFromLanguage(language *language.Language) (*Bag, error) {
	tiles := []Tile{}
	for _, letter := range slices.Sorted(maps.Keys(language.LetterDistribution)) {
		count := language.LetterDistribution[letter]
		score, exists := language.LetterScores[letter]
		if !exists {
			score = 0
		}
		for range count {
			tiles = append(tiles, Tile{Letter: letter, Score: score})
		}
	}
	for range language.Joker {
		tiles = append(tiles, Joker())
	}
	bag := Bag(tiles)
	return &bag, nil
}

// Create a deep copy of the bag
func (b Bag) DeepCopy() Bag {
	copiedTiles := make([]Tile, len(b))
	for i, tile := range b {
		copiedTiles[i] = tile.DeepCopy()
	}
	return Bag(copiedTiles)
}

// Draw a tile from the bag
func (b *Bag) Draw(amount int) []Tile {
	if len(*b) == 0 {
		return []Tile{}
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

// Exchange tiles in the bag with the given tiles
func (b *Bag) Exchange(tiles []Tile) ([]Tile, error) {
	if len(tiles) >= len(*b) {
		return nil, fmt.Errorf("not enough tiles in bag to exchange")
	}
	exchangedTiles := b.Draw(len(tiles))
	*b = append(*b, tiles...)
	return exchangedTiles, nil
}

// Encode the bag into a string representation. The tile encodings are separated by '|'.
func (b Bag) Encode() string {
	return EncodeTiles(b)
}

// Decode a bag from its string representation.
func DecodeBag(encoded string) (Bag, error) {
	tiles, err := DecodeTiles(encoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode bag: %v", err)
	}
	return Bag(tiles), nil
}
