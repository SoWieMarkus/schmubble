package game

import (
	"fmt"
	"sort"
)

// Represents a position on the board and a tile to be placed there
type Placement struct {
	// The position where the tile will be placed
	Coordinate Coordinate
	// The tile that will be placed
	Tile Tile
}

// Deep copy a placement
func (placement Placement) DeepCopy() Placement {
	return Placement{
		Coordinate: placement.Coordinate.DeepCopy(),
		Tile:       placement.Tile.DeepCopy(),
	}
}

// Represents a move in the game, consisting of multiple placements
type Move struct {
	// All tiles and positions that will be placed with this move
	TilesToPlace []Placement
	// Axis of the move, either horizontal or vertical
	Axis Axis
}

const MaxTilesPerMove = 7
const MinTilesPerMove = 1

// Helper function to deep copy a slice of placements
func deepCopyPlacements(placements []Placement) []Placement {
	copiedPlacements := make([]Placement, len(placements))
	for i, placement := range placements {
		copiedPlacements[i] = placement.DeepCopy()
	}
	return copiedPlacements
}

// Create a new move from a slice of placements
// Check that the move is valid. This checks:
// - Are all sub moves in the same column or row
// - No coordinate appears twice
// - At least one tile is placed
// We don't need to check if the positions are adjacent, since we can extend existing words.
// We also don't check if the coordinates are legit, since this can only be tested with the board.
// The provided tiles are copied and sorted in the correct order (left to right or top to bottom)
func NewMove(tilesToPlace []Placement) (*Move, error) {
	if len(tilesToPlace) < MinTilesPerMove || len(tilesToPlace) > MaxTilesPerMove {
		return nil, fmt.Errorf("a move must place between %d and %d tiles, got %d", MinTilesPerMove, MaxTilesPerMove, len(tilesToPlace))
	}

	// This is a special case where we don't need to check for row/column consistency
	// At the same time we can not determine an axis for a single tile move
	if len(tilesToPlace) == 1 {
		return &Move{
			TilesToPlace: deepCopyPlacements(tilesToPlace),
			Axis:         Horizontal(), // Single tile moves are considered horizontal
		}, nil
	}

	// Track coordinates to check for duplicates
	coordinates := make(map[string]bool)

	sameRow := true
	sameColumn := true
	for _, tileToPlace := range tilesToPlace {
		coordKey := fmt.Sprintf("%d,%d", tileToPlace.Coordinate.Row, tileToPlace.Coordinate.Column)

		// Check for duplicate coordinates
		if coordinates[coordKey] {
			return nil, fmt.Errorf("duplicate coordinate found: %s", coordKey)
		}

		coordinates[coordKey] = true

		if tileToPlace.Coordinate.Row != tilesToPlace[0].Coordinate.Row {
			sameRow = false
		}
		if tileToPlace.Coordinate.Column != tilesToPlace[0].Coordinate.Column {
			sameColumn = false
		}
	}

	if !sameRow && !sameColumn {
		return nil, fmt.Errorf("all tiles to be placed must be in the same row or column")
	}

	if sameRow && sameColumn {
		// This is only possible if there is only one placement, which is handled above
		return nil, fmt.Errorf("all tiles to be placed cannot be in the same position")
	}

	var axis Axis
	if sameRow {
		// Sort the placements by column
		sort.Slice(tilesToPlace, func(i, j int) bool {
			return tilesToPlace[i].Coordinate.Column < tilesToPlace[j].Coordinate.Column
		})
		axis = Horizontal()
	}
	if sameColumn {
		axis = Vertical()
		// Sort the placements by row
		sort.Slice(tilesToPlace, func(i, j int) bool {
			return tilesToPlace[i].Coordinate.Row < tilesToPlace[j].Coordinate.Row
		})
	}

	return &Move{
		TilesToPlace: tilesToPlace,
		Axis:         axis,
	}, nil
}
