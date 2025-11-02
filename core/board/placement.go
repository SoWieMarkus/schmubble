package board

import (
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/tiles"
)

// Represents a position on the board and a tile to be placed there
type TilePlacement struct {
	// The position where the tile will be placed
	Coordinate Coordinate `json:"coordinate" validate:"required"`
	// The tile that will be placed
	Tile tiles.Tile `json:"tile" validate:"required"`
}

// Deep copy a placement
func (placement *TilePlacement) DeepCopy() TilePlacement {
	return TilePlacement{
		Coordinate: placement.Coordinate.DeepCopy(),
		Tile:       placement.Tile.DeepCopy(),
	}
}

func (tp TilePlacement) Encode() string {
	return fmt.Sprintf("%s@%s", tp.Tile.Encode(), tp.Coordinate.Encode())
}

func (tp *TilePlacement) Decode(encoded string) error {
	parts := strings.Split(encoded, "@")
	if len(parts) != 2 {
		return fmt.Errorf("invalid tile placement encoding")
	}

	var tile tiles.Tile
	if err := tile.Decode(parts[0]); err != nil {
		return fmt.Errorf("invalid tile encoding in tile placement: %v", err)
	}

	var coordinate Coordinate
	if err := coordinate.Decode(parts[1]); err != nil {
		return fmt.Errorf("invalid coordinate encoding in tile placement: %v", err)
	}

	tp.Coordinate = coordinate
	tp.Tile = tile
	return nil
}

func EncodeTilePlacements(tiles []TilePlacement) string {
	encodedPlacements := make([]string, len(tiles))
	for i, placement := range tiles {
		encodedPlacements[i] = placement.Encode()
	}
	return strings.Join(encodedPlacements, "|")
}

func DecodeTilePlacements(data string) ([]TilePlacement, error) {
	placements := []TilePlacement{}
	if data == "" {
		return placements, nil
	}
	encodedPlacements := strings.SplitSeq(data, "|")
	for encodedPlacement := range encodedPlacements {
		var placement TilePlacement
		if err := placement.Decode(encodedPlacement); err != nil {
			return nil, fmt.Errorf("failed to decode tile placement: %v", err)
		}
		placements = append(placements, placement)
	}
	return placements, nil
}
