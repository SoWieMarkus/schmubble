package engine

import (
	"errors"
	"slices"

	"github.com/SoWieMarkus/schmubble/core/board"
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

var ErrExtractorNoWordFormed = errors.New("no word formed")
var ErrExtractorPlacementsNotContiguous = errors.New("placements are not contiguous")

/*
Move backword from the current coordinate and find all adjacent tiles.

	        v        Current
	...AAAAA_BBBB...
	   ^             Prefix
*/
func (e *Extractor) GetPrefix(current board.Coordinate, axis board.Axis) []board.WordCell {
	prefix := []board.WordCell{}

	for e.HasAdjacentTileInDirection(current, axis.Backward) {
		current = current.Move(axis.Backward)
		cell := e.GetCell(current).DeepCopy()
		// Add the cell at the front of the prefix
		wordCell := board.NewWordCell(cell, true)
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
func (e *Extractor) GetSuffix(current board.Coordinate, axis board.Axis) []board.WordCell {
	suffix := []board.WordCell{}

	for e.HasAdjacentTileInDirection(current, axis.Forward) {
		current = current.Move(axis.Forward)
		cell := e.GetCell(current).DeepCopy()
		// Add the cell at the end of the suffix
		wordCell := board.NewWordCell(cell, true)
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
func (e *Extractor) ExtractAdjacentWord(placement board.TilePlacement, mainWordAxis board.Axis) *board.Word {
	cells := []board.WordCell{}

	axis := mainWordAxis.Orthogonal()
	prefix := e.GetPrefix(placement.Coordinate, axis)

	cells = append(cells, prefix...)

	currentCell := e.GetCell(placement.Coordinate).DeepCopy()
	currentCell.Tile = &placement.Tile

	wordCell := board.NewWordCell(currentCell, false)
	cells = append(cells, wordCell)

	suffix := e.GetSuffix(placement.Coordinate, axis)

	cells = append(cells, suffix...)

	if len(cells) < MinWordLength {
		return nil
	}

	word := board.Word(cells)
	return &word
}

// Get all adjacent words formed by the given placements.
// This means all words that are orthogonal to the main word.
func (e *Extractor) ExtractAllAdjacentWords(placements []board.TilePlacement, mainWordAxis board.Axis) []board.Word {
	words := []board.Word{}
	for _, placement := range placements {
		word := e.ExtractAdjacentWord(placement, mainWordAxis)
		if word != nil {
			words = append(words, *word)
		}
	}
	return words
}

func (e *Extractor) ExtractMainWord(rawPlacements []board.TilePlacement, axis board.Axis) (board.Word, error) {
	if len(rawPlacements) == 0 {
		return board.Word{}, ErrExtractorNoWordFormed
	}

	// Copy placements
	placements := make([]board.TilePlacement, len(rawPlacements))
	for i, p := range rawPlacements {
		placements[i] = p.DeepCopy()
	}

	// Sort placements based on axis
	slices.SortFunc(placements, func(a, b board.TilePlacement) int {
		if axis == board.Horizontal() {
			return a.Coordinate.Column - b.Coordinate.Column
		}
		return a.Coordinate.Row - b.Coordinate.Row
	})

	// Get all tiles before the first placement
	prefix := e.GetPrefix(placements[0].Coordinate, axis)

	cells := []board.WordCell{}
	cells = append(cells, prefix...)

	current := placements[0].Coordinate
	for _, placement := range placements {
		// If the current coordinate is not the same as the placement coordinate,
		// there is a gap in the placements without tiles.
		if current != placement.Coordinate {
			return board.Word{}, ErrExtractorPlacementsNotContiguous
		}

		currentCell := e.GetCell(placement.Coordinate).DeepCopy()
		currentCell.Tile = &placement.Tile
		wordCell := board.NewWordCell(currentCell, false)
		cells = append(cells, wordCell)

		// Close gap to next placement
		for e.HasAdjacentTileInDirection(current, axis.Forward) {
			current = current.Move(axis.Forward)
			cell := e.GetCell(current).DeepCopy()
			wordCell := board.NewWordCell(cell, true)
			cells = append(cells, wordCell)
		}
		current = current.Move(axis.Forward)
	}

	if len(cells) < MinWordLength {
		return board.Word{}, ErrExtractorNoWordFormed
	}

	return board.Word(cells), nil
}
