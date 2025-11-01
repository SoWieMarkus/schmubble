package engine

import (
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

func (p *Processor) Process(placements []board.TilePlacement) (*board.Result, error) {
	if len(placements) == 0 {
		return nil, fmt.Errorf("no tiles to place")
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
		return nil, fmt.Errorf("invalid axis: %w", err)
	}

	// Check that the placements either cover the start cell or are adjacent to existing tiles.
	coversStartErr := p.validator.ValidateCoversStart(placements)
	adjacentTilesErr := p.validator.ValidateAdjacentTiles(placements)
	if coversStartErr != nil && adjacentTilesErr != nil {
		return nil, fmt.Errorf("tiles must cover the start cell or be adjacent to existing tiles")
	}

	// Extract all words formed by the placements and validate that they exist in the dictionary.
	mainWord, err := p.extractor.ExtractMainWord(placements, *axis)
	if err != nil {
		return nil, fmt.Errorf("failed to extract main word: %v", err)
	}

	if !p.language.HasWord(mainWord.String()) {
		return nil, fmt.Errorf("invalid main word formed: %s", mainWord.String())
	}

	adjacentWords := p.extractor.ExtractAllAdjacentWords(placements, *axis)
	for _, w := range adjacentWords {
		if !p.language.HasWord(w.String()) {
			return nil, fmt.Errorf("invalid adjacent word formed: %s", w.String())
		}
	}

	return &board.Result{
		AdjacentWords: adjacentWords,
		MainWord:      mainWord,
	}, nil
}
