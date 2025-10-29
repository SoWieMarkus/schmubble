package solver

import (
	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type ProcessingResult struct {
	Placements []board.TilePlacement
	Score      int
}

func ProcessPattern(b *board.Board, pattern Pattern, rack game.Rack) []ProcessingResult {
	results := []ProcessingResult{}

	// TODO: Fill pattern

	return results
}
