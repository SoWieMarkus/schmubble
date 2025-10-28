package engine

import (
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

type WordCell struct {
	Coordinate board.Coordinate
	Tile       board.Tile
	Effect     *board.Effect
	Locked     bool
}

func NewWordCell(cell board.Cell, locked bool) WordCell {
	copiedCell := cell.DeepCopy()
	return WordCell{
		Coordinate: copiedCell.Coordinate,
		Tile:       *copiedCell.Tile,
		Effect:     copiedCell.Effect,
		Locked:     locked,
	}
}

type Word struct {
	Cells []WordCell
}

func (w Word) Score() int {
	score := 0

	wordMultiplier := 1

	for _, cell := range w.Cells {
		characterMultiplier := 1

		if !cell.Locked && cell.Effect != nil {
			characterMultiplier = cell.Effect.CharacterMultiplier
			wordMultiplier *= cell.Effect.WordMultiplier
		}

		score += cell.Tile.Score * characterMultiplier
	}
	return score * wordMultiplier
}

func (w Word) String() string {
	runes := make([]rune, len(w.Cells))
	for _, cell := range w.Cells {
		runes = append(runes, cell.Tile.Letter)
	}
	return string(runes)
}

/*
Move backword from the current coordinate and find all adjacent tiles.

	        v        Current
	...AAAAA_BBBB...
	   ^             Prefix
*/
func (e *Extractor) GetPrefix(current board.Coordinate, axis board.Axis) []WordCell {
	prefix := []WordCell{}

	for e.HasAdjacentTileInDirection(current, axis.Backward) {
		current = current.Move(axis.Backward)
		cell := e.GetCell(current).DeepCopy()
		// Add the cell at the front of the prefix
		wordCell := NewWordCell(cell, true)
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
func (e *Extractor) GetSuffix(current board.Coordinate, axis board.Axis) []WordCell {

	suffix := []WordCell{}

	for e.HasAdjacentTileInDirection(current, axis.Forward) {
		current = current.Move(axis.Forward)
		cell := e.GetCell(current).DeepCopy()
		// Add the cell at the end of the suffix
		wordCell := NewWordCell(cell, true)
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
func (e *Extractor) ExtractAdjacentWord(placement board.TilePlacement, axis board.Axis) *Word {
	cells := []WordCell{}

	prefix := e.GetPrefix(placement.Coordinate, axis)

	cells = append(cells, prefix...)

	currentCell := e.GetCell(placement.Coordinate).DeepCopy()
	currentCell.Tile = &placement.Tile

	wordCell := NewWordCell(currentCell, false)
	cells = append(cells, wordCell)

	suffix := e.GetSuffix(placement.Coordinate, axis)

	cells = append(cells, suffix...)

	if len(cells) < MinWordLength {
		return nil
	}

	return &Word{
		Cells: cells,
	}
}

// Get all adjacent words formed by the given placements.
// This means all words that are orthogonal to the main word.
// The related methods uses axis.Orthogonal()
func (e *Extractor) ExtractAllAdjacentWords(placements []board.TilePlacement, axis board.Axis) []Word {
	words := []Word{}
	for _, placement := range placements {
		word := e.ExtractAdjacentWord(placement, axis.Orthogonal())
		if word != nil {
			words = append(words, *word)
		}
	}
	return words
}

func (e *Extractor) ExtractMainWord(placements []board.TilePlacement, axis board.Axis) (Word, error) {
	return Word{}, nil
}
