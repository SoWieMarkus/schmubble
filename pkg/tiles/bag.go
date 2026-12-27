package tiles

import (
	"cmp"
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
	return NewScaledBag(language, 100)
}

// NewScaledBag fills a bag with percent of the tiles of the language, in the
// order of NewBagFromLanguage. Every tile keeps its share. Where that is no
// whole number, the largest fractions are rounded up until the bag is full, of
// equal ones the tiles worth the least: half a bag has no Q or X.
func NewScaledBag(language *language.Language, percent int) (*Bag, error) {
	if percent <= 0 {
		return nil, fmt.Errorf("invalid bag size of %d percent", percent)
	}
	type share struct {
		tile            Tile
		count, fraction int
	}
	shares := []share{}
	total := 0
	add := func(tile Tile, count int) {
		total += count
		shares = append(shares, share{tile: tile, count: count * percent / 100, fraction: count * percent % 100})
	}
	for _, letter := range slices.Sorted(maps.Keys(language.LetterDistribution)) {
		add(Tile{Letter: letter, Score: language.LetterScores[letter]}, language.LetterDistribution[letter])
	}
	add(Joker(), language.Joker)

	missing := (total*percent + 50) / 100
	byFraction := make([]*share, len(shares))
	for i := range shares {
		missing -= shares[i].count
		byFraction[i] = &shares[i]
	}
	slices.SortStableFunc(byFraction, func(a, b *share) int {
		return cmp.Or(cmp.Compare(b.fraction, a.fraction), cmp.Compare(a.tile.Score, b.tile.Score))
	})
	for _, s := range byFraction[:max(missing, 0)] {
		s.count++
	}

	bag := Bag{}
	for _, s := range shares {
		for range s.count {
			bag = append(bag, s.tile)
		}
	}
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
