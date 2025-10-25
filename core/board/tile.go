package board

import (
	"fmt"
	"strconv"
	"strings"
)

// Represents a position on the board and a tile to be placed there
type TilePlacement struct {
	// The position where the tile will be placed
	Coordinate Coordinate `json:"coordinate" validate:"required"`
	// The tile that will be placed
	Tile Tile `json:"tile" validate:"required"`
}

// Deep copy a placement
func (placement *TilePlacement) DeepCopy() TilePlacement {
	return TilePlacement{
		Coordinate: placement.Coordinate.DeepCopy(),
		Tile:       placement.Tile.DeepCopy(),
	}
}

func (tp TilePlacement) Encode() string {
	return fmt.Sprintf("%s@%d_%d", tp.Tile.Encode(), tp.Coordinate.Row, tp.Coordinate.Column)
}

func DecodeTilePlacement(encoded string) (*TilePlacement, error) {
	parts := strings.Split(encoded, "@")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid tile placement encoding")
	}

	coordParts := strings.Split(parts[1], "_")
	if len(coordParts) != 2 {
		return nil, fmt.Errorf("invalid coordinate encoding in tile placement")
	}

	row, err := strconv.Atoi(coordParts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid row in coordinate encoding")
	}

	column, err := strconv.Atoi(coordParts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid column in coordinate encoding")
	}

	tile, err := DecodeTile(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid tile encoding in tile placement")
	}

	return &TilePlacement{
		Coordinate: Coordinate{Row: row, Column: column},
		Tile:       *tile,
	}, nil
}

const JokerTileLetter = '*'

// Represents a tile in the game
type Tile struct {
	// The letter on the tile, e.g., 'A', 'B', etc. For a joker tile, this can be a placeholder like '*'.
	Letter rune `json:"letter" validate:"required"`
	// The score value of the tile.
	Score int `json:"score" validate:"min=0,required"`
	// Indicates if the tile is a joker tile.
	IsJoker bool `json:"is_joker" validate:"required"`
}

// Create a new Tile
func NewTile(letter rune, score int) Tile {
	return Tile{Letter: letter, Score: score, IsJoker: false}
}

// Get a new Joker tile
func Joker() Tile {
	return Tile{Letter: JokerTileLetter, Score: 0, IsJoker: true}
}

// Create a deep copy of the tile
func (t Tile) DeepCopy() Tile {
	return Tile{
		Letter:  t.Letter,
		Score:   t.Score,
		IsJoker: t.IsJoker,
	}
}

func (t Tile) Encode() string {
	if t.IsJoker {
		return fmt.Sprintf("%v_%d_%v", string(t.Letter), t.Score, string(JokerTileLetter))
	}
	return fmt.Sprintf("%v_%d", string(t.Letter), t.Score)
}

func DecodeTile(encoded string) (*Tile, error) {
	parts := strings.Split(encoded, "_")
	// Length 2: normal tile, Length 3: joker tile
	if len(parts) < 2 || len(parts) > 3 {
		return nil, fmt.Errorf("invalid tile encoding")
	}
	runes := []rune(parts[0])
	if len(runes) != 1 {
		return nil, fmt.Errorf("invalid tile letter encoding")
	}
	letter := runes[0]
	score, err := strconv.Atoi(parts[1])
	if err != nil {
		// Handle error
		return nil, fmt.Errorf("invalid tile encoding")
	}

	if len(parts) == 3 {
		joker := parts[2]
		if joker != string(JokerTileLetter) {
			return nil, fmt.Errorf("invalid joker tile encoding")
		}

		return &Tile{
			Letter:  letter,
			Score:   score,
			IsJoker: true,
		}, nil
	}

	return &Tile{
		Letter:  letter,
		Score:   score,
		IsJoker: false,
	}, nil
}
