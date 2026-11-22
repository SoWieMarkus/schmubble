// Package level describes single player levels: a board with a few words on
// it and a rack. The player makes one move, and its score decides which
// medal they earn. The thresholds of the medals are derived from every move
// the solver finds for the position (see Generate).
package level

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Medal is the reward for the score of a move.
type Medal string

const (
	MedalNone     Medal = "none"
	MedalBronze   Medal = "bronze"
	MedalSilver   Medal = "silver"
	MedalGold     Medal = "gold"
	MedalChampion Medal = "champion"
)

// Medals lists every medal from the lowest to the highest.
func Medals() []Medal {
	return []Medal{MedalNone, MedalBronze, MedalSilver, MedalGold, MedalChampion}
}

// Thresholds are the minimum scores of the medals. Champion is the score of
// the best possible move.
type Thresholds struct {
	Bronze   int `json:"bronze"`
	Silver   int `json:"silver"`
	Gold     int `json:"gold"`
	Champion int `json:"champion"`
}

// Valid reports whether every medal needs strictly more points than the one
// below it.
func (t Thresholds) Valid() bool {
	return 0 < t.Bronze && t.Bronze < t.Silver && t.Silver < t.Gold && t.Gold < t.Champion
}

// Medal returns the medal a move with score earns.
func (t Thresholds) Medal(score int) Medal {
	switch {
	case score >= t.Champion:
		return MedalChampion
	case score >= t.Gold:
		return MedalGold
	case score >= t.Silver:
		return MedalSilver
	case score >= t.Bronze:
		return MedalBronze
	}
	return MedalNone
}

// Level is a single player puzzle. Board, Tiles and Rack use the encodings
// of pkg/board and pkg/tiles, so a level file stays small and readable.
type Level struct {
	// Position in the list of levels of the language, starting at 1. It never
	// changes once a level is published, scores are stored by it.
	Number int `json:"number"`
	// Name of the board preset the layout was taken from.
	Preset string `json:"preset"`
	// Board layout as board.Encode().
	Board string `json:"board"`
	// Tiles already on the board as board.EncodeTilePlacements().
	Tiles string `json:"tiles"`
	// Tiles the player can use as tiles.EncodeTiles().
	Rack       string     `json:"rack"`
	Thresholds Thresholds `json:"thresholds"`
	// Number of different legal moves.
	Moves int `json:"moves"`
	// Seed the generator built the level from, to reproduce it.
	Seed int64 `json:"seed"`
	// Content id of Board, Tiles and Rack, see PositionID. The position of a
	// published level never changes, so neither does this id.
	PositionID string `json:"positionId"`
	// Content id of the dictionary Moves and Thresholds were computed with.
	DictionaryID string `json:"dictionaryId"`
	// Set when the level no longer makes a good puzzle with the dictionary
	// of DictionaryID. It keeps its number and thresholds capped to the best
	// move, which need not be strictly increasing anymore.
	Legacy bool `json:"legacy,omitempty"`
}

// ComputePositionID returns the content id of the position of l: its board,
// the tiles on it and the rack.
func (l *Level) ComputePositionID() string {
	return content.IDOf(l.Board, l.Tiles, l.Rack)
}

// Position decodes the board with its tiles and the rack.
func (l *Level) Position() (*board.Board, tiles.Rack, error) {
	b, err := board.FromString(l.Board)
	if err != nil {
		return nil, nil, fmt.Errorf("level %d: board: %w", l.Number, err)
	}
	placed, err := board.DecodeTilePlacements(l.Tiles)
	if err != nil {
		return nil, nil, fmt.Errorf("level %d: tiles: %w", l.Number, err)
	}
	if err := b.SetTile(placed...); err != nil {
		return nil, nil, fmt.Errorf("level %d: tiles: %w", l.Number, err)
	}
	rack, err := tiles.DecodeRack(l.Rack)
	if err != nil {
		return nil, nil, fmt.Errorf("level %d: rack: %w", l.Number, err)
	}
	return b, rack, nil
}
