package board

// Represents a position on the board and a tile to be placed there
type TilePlacement struct {
	// The position where the tile will be placed
	Coordinate Coordinate
	// The tile that will be placed
	Tile Tile
}

// Deep copy a placement
func (placement *TilePlacement) DeepCopy() TilePlacement {
	return TilePlacement{
		Coordinate: placement.Coordinate.DeepCopy(),
		Tile:       placement.Tile.DeepCopy(),
	}
}

const JokerTileLetter = '?'

// Represents a tile in the game
type Tile struct {
	// The letter on the tile, e.g., 'A', 'B', etc. For a joker tile, this can be a placeholder like '?'.
	Letter rune
	// The score value of the tile.
	Score int
	// Indicates if the tile is a joker tile.
	IsJoker bool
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
