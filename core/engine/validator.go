package engine

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
)

type Validator struct {
	board.Board
}

func NewValidator(board *board.Board) *Validator {
	return &Validator{
		Board: *board,
	}
}

var ErrValidatorDuplicatePlacement = func(row, column int) error {
	return fmt.Errorf("duplicate placement found at %d-%d", row, column)
}
var ErrValidatorInvalidCell = func(row, column int) error {
	return fmt.Errorf("cell row=%d, column=%d is invalid", row, column)
}
var ErrValidatorNoAdjacentTiles = fmt.Errorf("no adjacent tiles found for placements")
var ErrValidatorNoPlacements = fmt.Errorf("no placements provided")
var ErrValidatorNoAxisDetermined = fmt.Errorf("couldn't determine axis for placements")
var ErrValidatorPlacementsNotAligned = fmt.Errorf("placements are not aligned")
var ErrValidatorNoStartCoverage = fmt.Errorf("placements do not cover the start cell")

// Validates that all placements are aligned either horizontally or vertically.
// If they are not aligned, an error is returned.
// If they are aligned, the corresponding axis is returned.
func (v *Validator) ValidateAxis(placements []board.TilePlacement) (*board.Axis, error) {
	if len(placements) == 0 {
		return nil, ErrValidatorNoPlacements
	}

	vertical := board.Vertical()
	horizontal := board.Horizontal()

	if len(placements) == 1 {
		placement := placements[0]
		if v.HasAdjacentTileInDirection(placement.Coordinate, vertical.Forward) || v.HasAdjacentTileInDirection(placement.Coordinate, vertical.Backward) {
			return &vertical, nil
		}
		if v.HasAdjacentTileInDirection(placement.Coordinate, horizontal.Forward) || v.HasAdjacentTileInDirection(placement.Coordinate, horizontal.Backward) {
			return &horizontal, nil
		}
		return nil, ErrValidatorNoAxisDetermined
	}

	sameRow := true
	sameColumn := true
	firstRow := placements[0].Coordinate.Row
	firstColumn := placements[0].Coordinate.Column

	for _, placement := range placements[1:] {
		if placement.Coordinate.Row != firstRow {
			sameRow = false
		}
		if placement.Coordinate.Column != firstColumn {
			sameColumn = false
		}
	}

	if sameRow && sameColumn {
		return nil, ErrValidatorDuplicatePlacement(firstRow, firstColumn)
	}

	if !sameRow && !sameColumn {
		return nil, ErrValidatorPlacementsNotAligned
	}

	if sameRow {
		return &horizontal, nil
	}

	return &vertical, nil
}

// Validates that there are no duplicate placements
func (v *Validator) ValidateNoDuplicates(placements []board.TilePlacement) error {
	seen := make(map[string]bool)
	for _, placement := range placements {
		key := fmt.Sprintf("%d-%d", placement.Coordinate.Row, placement.Coordinate.Column)
		if seen[key] {
			return ErrValidatorDuplicatePlacement(placement.Coordinate.Row, placement.Coordinate.Column)
		}
		seen[key] = true
	}
	return nil
}

// Validates that all positions exist on the board and are empty.
func (v *Validator) ValidateCellsExistAndAreEmpty(placements []board.TilePlacement) error {
	for _, placement := range placements {
		cell := v.GetCell(placement.Coordinate)
		if cell == nil || !cell.IsEmpty() {
			return ErrValidatorInvalidCell(placement.Coordinate.Row, placement.Coordinate.Column)
		}
	}
	return nil
}

// Validates that at least one tile is adjacent to an existing tile on the board
func (v *Validator) ValidateAdjacentTiles(placements []board.TilePlacement) error {
	for _, placement := range placements {
		coordinate := placement.Coordinate
		if v.HasAdjacentTile(coordinate) {
			return nil
		}
	}
	return ErrValidatorNoAdjacentTiles
}

// Validates that at least one placement covers the start cell.
func (v *Validator) ValidateCoversStart(placements []board.TilePlacement) error {
	for _, placement := range placements {
		cell := v.GetCell(placement.Coordinate)
		if !cell.IsEmpty() {
			continue
		}
		effect := cell.Effect
		if effect != nil && effect.Type == board.EffectTypeStart {
			return nil
		}
	}
	return ErrValidatorNoStartCoverage
}
