// Package daily describes the daily challenges: one single player position
// per day and language. A challenge is played like a level (one move, see
// pkg/level), but has no medals. Its best possible move, the solution, is
// only revealed once its day is over.
//
// Challenges are not embedded. tools/level_generator writes them into a
// directory, one file per language and day (see Path), which the server
// reads at runtime.
package daily

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// DateLayout is how days are written: in file names, in challenge files and
// in the API. Days are UTC days.
const DateLayout = "2006-01-02"

// Solution is the best possible move of a challenge.
type Solution struct {
	Score int `json:"score"`
	// The move as board.EncodeTilePlacements().
	Placements string `json:"placements"`
	// Every word the move forms, the main word first.
	Words []string `json:"words"`
}

// Challenge is the position of one day in one language. Board, Tiles and
// Rack use the encodings of pkg/board and pkg/tiles, like pkg/level.
type Challenge struct {
	// The UTC day the challenge is played on, as DateLayout.
	Date     string `json:"date"`
	Language string `json:"language"`
	// Name of the board preset the layout was taken from.
	Preset string `json:"preset"`
	// Board layout as board.Encode().
	Board string `json:"board"`
	// Tiles already on the board as board.EncodeTilePlacements().
	Tiles string `json:"tiles"`
	// Tiles the player can use as tiles.EncodeTiles().
	Rack string `json:"rack"`
	// Number of different legal moves.
	Moves int `json:"moves"`
	// Seed the generator built the position from.
	Seed int64 `json:"seed"`
	// Content id of Board, Tiles and Rack.
	PositionID string `json:"positionId"`
	// Content id of the dictionary Moves and Solution were computed with.
	DictionaryID string   `json:"dictionaryId"`
	Solution     Solution `json:"solution"`
}

// ComputePositionID returns the content id of the position: board, tiles on
// it and rack. It is computed like level.Level.ComputePositionID.
func (c *Challenge) ComputePositionID() string {
	return content.IDOf(c.Board, c.Tiles, c.Rack)
}

// Day returns the day of the challenge.
func (c *Challenge) Day() (time.Time, error) {
	return ParseDate(c.Date)
}

// Position decodes the board with its tiles and the rack.
func (c *Challenge) Position() (*board.Board, tiles.Rack, error) {
	b, err := board.FromString(c.Board)
	if err != nil {
		return nil, nil, fmt.Errorf("challenge %s: board: %w", c.Date, err)
	}
	placed, err := board.DecodeTilePlacements(c.Tiles)
	if err != nil {
		return nil, nil, fmt.Errorf("challenge %s: tiles: %w", c.Date, err)
	}
	if err := b.SetTile(placed...); err != nil {
		return nil, nil, fmt.Errorf("challenge %s: tiles: %w", c.Date, err)
	}
	rack, err := tiles.DecodeRack(c.Rack)
	if err != nil {
		return nil, nil, fmt.Errorf("challenge %s: rack: %w", c.Date, err)
	}
	return b, rack, nil
}

// SolutionPlacements decodes the move of the solution.
func (c *Challenge) SolutionPlacements() ([]board.TilePlacement, error) {
	return board.DecodeTilePlacements(c.Solution.Placements)
}

// ErrInvalid is returned by Parse for a file that is no valid challenge.
var ErrInvalid = errors.New("invalid challenge")

// Parse reads a challenge file and checks that it is complete: a valid
// date, a position that decodes and matches its id, and a solution.
func Parse(raw []byte) (Challenge, error) {
	var c Challenge
	if err := json.Unmarshal(raw, &c); err != nil {
		return Challenge{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if _, err := ParseDate(c.Date); err != nil {
		return Challenge{}, fmt.Errorf("%w: date %q", ErrInvalid, c.Date)
	}
	if c.Language == "" {
		return Challenge{}, fmt.Errorf("%w: no language", ErrInvalid)
	}
	if _, _, err := c.Position(); err != nil {
		return Challenge{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if c.PositionID != c.ComputePositionID() {
		return Challenge{}, fmt.Errorf("%w: position id %s does not match the position", ErrInvalid, c.PositionID)
	}
	if c.Solution.Score <= 0 {
		return Challenge{}, fmt.Errorf("%w: no solution", ErrInvalid)
	}
	if _, err := c.SolutionPlacements(); err != nil {
		return Challenge{}, fmt.Errorf("%w: solution: %w", ErrInvalid, err)
	}
	return c, nil
}

// Path is the file of the challenge of a language on a day:
// <dir>/<language>/<date>.json.
func Path(dir, language string, day time.Time) string {
	return filepath.Join(dir, language, FormatDate(day)+".json")
}

// ParseDate parses a day written as DateLayout. The result is midnight UTC.
func ParseDate(s string) (time.Time, error) {
	return time.Parse(DateLayout, s)
}

// FormatDate writes the UTC day of t as DateLayout.
func FormatDate(t time.Time) string {
	return t.UTC().Format(DateLayout)
}

// Today returns the UTC day of now, at midnight.
func Today(now time.Time) time.Time {
	return Truncate(now)
}

// Truncate returns midnight UTC of the day of t.
func Truncate(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
