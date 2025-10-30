package solver

import (
	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type PatternPermutations map[int][][]board.Tile

func CalculateRackPermutations(rack game.Rack, language *dictionary.Language) *PatternPermutations {
	permutations := make(PatternPermutations)

	// Helper function to recursively generate permutations
	var generate func(current []board.Tile, remaining []board.Tile, length int)
	generate = func(current []board.Tile, remaining []board.Tile, length int) {
		if len(current) == length {
			// Store the permutation in the map by its length
			permutations[length] = append(permutations[length], append([]board.Tile{}, current...))
			return
		}

		for i, tile := range remaining {
			// Handle jokers by expanding them to all possible letters
			if tile.IsJoker {
				for _, letter := range language.Alphabet {
					jokerTile := board.Tile{
						Letter:  letter,
						Score:   0, // Jokers typically have no score
						IsJoker: true,
					}
					newRemaining := append([]board.Tile{}, remaining[:i]...)
					newRemaining = append(newRemaining, remaining[i+1:]...)
					generate(append(current, jokerTile), newRemaining, length)
				}
			} else {
				newRemaining := append([]board.Tile{}, remaining[:i]...)
				newRemaining = append(newRemaining, remaining[i+1:]...)
				generate(append(current, tile), newRemaining, length)
			}
		}
	}

	// Generate permutations for all lengths from 1 to len(rack)
	for length := 1; length <= len(rack); length++ {
		generate([]board.Tile{}, rack, length)
	}

	return &permutations
}
