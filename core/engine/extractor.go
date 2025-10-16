package engine

import "github.com/SoWieMarkus/schmubble/core/board"

type Extractor struct {
	Board *board.Board
}

func NewExtractor(board *board.Board) *Extractor {
	return &Extractor{
		Board: board,
	}
}

func (e *Extractor) ExtractAdjacentWords(placements []board.TilePlacement) ([]board.Word, error) {
	return nil, nil
}

func (e *Extractor) ExtractMainWord(placements []board.TilePlacement, axis board.Axis) (*board.Word, error) {
	return nil, nil
}
