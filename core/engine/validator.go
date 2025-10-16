package engine

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
)

type Validator struct {
	board *board.Board
}

func NewValidator(board *board.Board) *Validator {
	return &Validator{
		board: board,
	}
}

// Validates that all placements are aligned either horizontally or vertically.
// If they are not aligned, an error is returned.
// If they are aligned, the corresponding axis is returned.
func (v *Validator) ValidateAxis(placements []board.TilePlacement) (*board.Axis, error) {
	if len(placements) == 0 {
		return nil, fmt.Errorf("no placements provided")
	}

	vertical := board.Vertical()
	horizontal := board.Horizontal()

	if len(placements) == 1 {
		placement := placements[0]
		if v.board.HasAdjacentTileInDirection(placement.Coordinate, vertical.Forward) || v.board.HasAdjacentTileInDirection(placement.Coordinate, vertical.Backward) {
			return &vertical, nil
		}
		if v.board.HasAdjacentTileInDirection(placement.Coordinate, horizontal.Forward) || v.board.HasAdjacentTileInDirection(placement.Coordinate, horizontal.Backward) {
			return &horizontal, nil
		}
		return nil, fmt.Errorf("couldn't determine axis for single tile placement (no adjacent tiles)")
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
		return nil, fmt.Errorf("all placements are at the same position")
	}

	if !sameRow && !sameColumn {
		return nil, fmt.Errorf("placements are not aligned")
	}

	if sameRow {
		axis := board.Horizontal()
		return &axis, nil
	}

	axis := board.Vertical()
	return &axis, nil
}

// Validates that there are no duplicate placements
func (v *Validator) ValidateNoDuplicates(placements []board.TilePlacement) error {
	seen := make(map[string]bool)
	for _, placement := range placements {
		key := fmt.Sprintf("%d-%d", placement.Coordinate.Row, placement.Coordinate.Column)
		if seen[key] {
			return fmt.Errorf("duplicate placement found at %d-%d", placement.Coordinate.Row, placement.Coordinate.Column)
		}
		seen[key] = true
	}
	return nil
}

// Validates that all positions exist on the board and are empty.
func (v *Validator) ValidateCellsExistAndAreEmpty(placements []board.TilePlacement) error {
	for _, placement := range placements {
		cell := v.board.GetCell(placement.Coordinate)
		if cell == nil || !cell.IsEmpty() {
			return fmt.Errorf("invalid placement at %d-%d", placement.Coordinate.Row, placement.Coordinate.Column)
		}
	}
	return nil
}

// Validates that at least one tile is adjacent to an existing tile on the board
func (v *Validator) ValidateAdjacentTiles(placements []board.TilePlacement) error {
	for _, placement := range placements {
		coordinate := placement.Coordinate
		if v.board.HasAdjacentTile(coordinate) {
			return nil
		}
	}
	return fmt.Errorf("no adjacent tiles found for placements")
}

// Validates that at least one placement covers the start cell.
func (v *Validator) ValidateCoversStart(placements []board.TilePlacement) error {
	for _, placement := range placements {
		cell := v.board.GetCell(placement.Coordinate)
		if cell == nil {
			return fmt.Errorf("invalid placement at %d-%d", placement.Coordinate.Row, placement.Coordinate.Column)
		}
		// We allow multiple Start cells with our board setup.
		// So we need to check here if the start effect is still available (and used by another tile).
		if !cell.IsEmpty() {
			continue
		}
		effect := cell.Effect
		if effect != nil && effect.Type == board.EffectTypeStart {
			return nil
		}
	}
	return fmt.Errorf("tiles do not cover any start effect")
}
