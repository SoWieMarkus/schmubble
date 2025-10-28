package solver

import "github.com/SoWieMarkus/schmubble/core/board"

type ProcessingResult struct {
	Placements []board.TilePlacement
	Score      int
}

func ProcessPattern(b *board.Board, pattern Pattern, rack []board.Tile) []ProcessingResult {
	results := []ProcessingResult{}

	// TODO: Fill pattern

	return results
}
