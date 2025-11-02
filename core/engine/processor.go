package engine

import (
	"errors"
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Processor struct {
	board     *board.Board
	extractor *Extractor
	validator *Validator
	language  *dictionary.Language
}

func NewProcessor(board *board.Board, language *dictionary.Language) *Processor {
	return &Processor{
		board:     board,
		extractor: NewExtractor(board),
		validator: NewValidator(board),
		language:  language,
	}
}

var ErrProcessorNoTilesToPlace = errors.New("no tiles to place")
var ErrProcessorInvalidPlacement = errors.New("invalid tile placement")
var ErrProcessorInvalidWordFormed = func(word string) error {
	return fmt.Errorf("invalid word formed: %s", word)
}

func (p *Processor) Process(placements []board.TilePlacement) (*board.Result, error) {
	if len(placements) == 0 {
		return nil, ErrProcessorNoTilesToPlace
	}

	// Check that all placements have valid coordinates and the cells are empty
	if err := p.validator.ValidateCellsExistAndAreEmpty(placements); err != nil {
		return nil, err
	}

	// Validate that we are not placing two or more tiles on the same coordinate
	if err := p.validator.ValidateNoDuplicates(placements); err != nil {
		return nil, err
	}

	// Get the axis of the placements (horizontal or vertical).
	// This also checks that all placements are in a line.
	axis, err := p.validator.ValidateAxis(placements)
	if err != nil {
		return nil, err
	}

	// Check that the placements either cover the start cell or are adjacent to existing tiles.
	coversStartErr := p.validator.ValidateCoversStart(placements)
	adjacentTilesErr := p.validator.ValidateAdjacentTiles(placements)
	if coversStartErr != nil && adjacentTilesErr != nil {
		return nil, ErrProcessorInvalidPlacement
	}

	// Extract all words formed by the placements and validate that they exist in the dictionary.
	mainWord, err := p.extractor.ExtractMainWord(placements, *axis)
	if err != nil {
		return nil, err
	}

	if !p.language.HasWord(mainWord.String()) {
		return nil, ErrProcessorInvalidWordFormed(mainWord.String())
	}

	adjacentWords := p.extractor.ExtractAllAdjacentWords(placements, *axis)
	for _, w := range adjacentWords {
		if !p.language.HasWord(w.String()) {
			return nil, ErrProcessorInvalidWordFormed(w.String())
		}
	}

	return board.NewResult(mainWord, adjacentWords), nil
}
