package engine

import (
	"slices"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type Extractor struct {
	board.Board
}

func NewExtractor(board *board.Board) *Extractor {
	return &Extractor{
		Board: *board,
	}
}

const MinWordLength = 2

/*
Move backword from the current coordinate and find all adjacent tiles.

	        v        Current
	...AAAAA_BBBB...
	   ^             Prefix
*/
func (e *Extractor) GetPrefix(current board.Coordinate, axis board.Axis) []game.WordCell {
	prefix := []game.WordCell{}

	for e.HasAdjacentTileInDirection(current, axis.Backward) {
		current = current.Move(axis.Backward)
		cell := e.GetCell(current).DeepCopy()
		// Add the cell at the front of the prefix
		wordCell := game.NewWordCell(cell, true)
		prefix = slices.Insert(prefix, 0, wordCell)
	}

	return prefix
}

/*
Move forward from the current coordinate and find all adjacent tiles.

	        v        Current
	...AAAAA_BBBB...
	            ^    Prefix
*/
func (e *Extractor) GetSuffix(current board.Coordinate, axis board.Axis) []game.WordCell {
	suffix := []game.WordCell{}

	for e.HasAdjacentTileInDirection(current, axis.Forward) {
		current = current.Move(axis.Forward)
		cell := e.GetCell(current).DeepCopy()
		// Add the cell at the end of the suffix
		wordCell := game.NewWordCell(cell, true)
		suffix = append(suffix, wordCell)
	}

	return suffix
}

/*
Find the adjacent prefix and suffix for the given placement and return the formed word.
At the placement coordinate, the tile from the placement is used.

	        v        Current (Tile will be inserted here)
	...AAAAA_BBBB...
	   ^        ^    Word
*/
func (e *Extractor) ExtractAdjacentWord(placement board.TilePlacement, axis board.Axis) *game.Word {
	cells := []game.WordCell{}

	prefix := e.GetPrefix(placement.Coordinate, axis)

	cells = append(cells, prefix...)

	currentCell := e.GetCell(placement.Coordinate).DeepCopy()
	currentCell.Tile = &placement.Tile

	wordCell := game.NewWordCell(currentCell, false)
	cells = append(cells, wordCell)

	suffix := e.GetSuffix(placement.Coordinate, axis)

	cells = append(cells, suffix...)

	if len(cells) < MinWordLength {
		return nil
	}

	return &game.Word{
		Cells: cells,
	}
}

// Get all adjacent words formed by the given placements.
// This means all words that are orthogonal to the main word.
// The related methods uses axis.Orthogonal()
func (e *Extractor) ExtractAllAdjacentWords(placements []board.TilePlacement, axis board.Axis) []game.Word {
	words := []game.Word{}
	for _, placement := range placements {
		word := e.ExtractAdjacentWord(placement, axis.Orthogonal())
		if word != nil {
			words = append(words, *word)
		}
	}
	return words
}

func (e *Extractor) ExtractMainWord(placements []board.TilePlacement, axis board.Axis) (game.Word, error) {
	return game.Word{}, nil
}
