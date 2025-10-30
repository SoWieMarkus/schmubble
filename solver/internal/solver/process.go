package solver

import (
	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type ProcessingResult struct {
	Placements []board.TilePlacement
	Score      int
}

func ProcessPattern(b *board.Board, pattern Pattern, rack game.Rack, language *dictionary.Language) []ProcessingResult {
	results := []ProcessingResult{}

	// TODO: Calculate every possible combination of tiles from the rack that fit the pattern
	// Store them by length
	// Get amount of empty cells in the pattern
	// try every combination of tiles from the rack that has the same length as the empty cells in the pattern
	// (other cases are covered by smaller/larger patterns)
	// TODO: what to do with jokers?
	// extract words + main word
	// check if all words are valid
	// TODO: Fill pattern

	return results
}
