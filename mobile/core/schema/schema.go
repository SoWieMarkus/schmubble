// Package schema holds the JSON shapes the mobile core takes and returns.
// They live apart from package core so gomobile binds only its functions;
// the apps decode the same shapes with their own JSON library.
package schema

import (
	"github.com/SoWieMarkus/schmubble/pkg/match/memstate"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
)

// Placement is a tile on the board or a tile to place.
type Placement struct {
	Row    int    `json:"row"`
	Column int    `json:"column"`
	Letter string `json:"letter"`
	// Points of the tile, only in results.
	Score   int  `json:"score"`
	IsJoker bool `json:"isJoker"`
}

// MoveError is why a move breaks the rules.
type MoveError struct {
	Code string `json:"code"`
	// The invalid word, for invalid_word.
	Word string `json:"word,omitempty"`
}

// PositionRequest is a position: a board layout with tiles and a rack, in
// the encodings of a level file (board.Encode, board.EncodeTilePlacements,
// tiles.EncodeTiles).
type PositionRequest struct {
	Board string `json:"board"`
	Tiles string `json:"tiles"`
	Rack  string `json:"rack"`
}

// PreviewRequest checks placements in a position.
type PreviewRequest struct {
	PositionRequest
	Placements []Placement `json:"placements"`
}

// PreviewResult is the outcome of a preview.
type PreviewResult struct {
	Valid bool         `json:"valid"`
	Score int          `json:"score"`
	Words []rules.Word `json:"words"`
	// Set when Valid is false.
	Error *MoveError `json:"error,omitempty"`
}

// SolveRequest lists the legal moves of a position.
type SolveRequest struct {
	PositionRequest
	// Return at most this many moves, 0 for all.
	Limit int `json:"limit"`
}

// SolvedMove is a legal move of a position.
type SolvedMove struct {
	Placements []Placement  `json:"placements"`
	Score      int          `json:"score"`
	Words      []rules.Word `json:"words"`
}

// Seat is a player of a new game.
type Seat struct {
	// Empty for the human, else easy, medium, hard or expert.
	Bot string `json:"bot,omitempty"`
}

// NewGameRequest starts an offline game.
type NewGameRequest struct {
	// Board preset, empty for the default board. It decides the mode of the
	// game, see match.ModeOf.
	Preset string `json:"preset"`
	// Players in turn order. Player ids are 1 to n in this order.
	Seats []Seat `json:"seats"`
	// Seed of the bag. The same seed gives the same game.
	Seed int64 `json:"seed"`
}

// TileInput is a tile of the rack to exchange.
type TileInput struct {
	Letter  string `json:"letter"`
	IsJoker bool   `json:"isJoker"`
}

// MoveRequest is a move of a player.
type MoveRequest struct {
	PlayerID int64  `json:"playerId"`
	Type     string `json:"type"`
	// Tiles to place, for type place.
	Placements []Placement `json:"placements,omitempty"`
	// Tiles to swap, for type exchange.
	Exchange []TileInput `json:"exchange,omitempty"`
}

// AssistResult is the help for the player on turn in an offline game, see
// pkg/assist. The app shows only the assists the game was created with.
type AssistResult struct {
	// Whether any word can be placed. Exchanging or passing is possible
	// either way.
	HasMove bool `json:"hasMove"`
	// Score of the best possible placement, 0 without one.
	BestScore int `json:"bestScore"`
}

// PlayResult is the outcome of a move.
type PlayResult struct {
	// The game after the move. Unchanged when the move was rejected.
	State *memstate.Game `json:"state"`
	// The move as recorded, nil when it was rejected.
	Move *memstate.Move `json:"move,omitempty"`
	// Why the move was rejected.
	Error *MoveError `json:"error,omitempty"`
}

// BoardPreset is a board a game can be played on.
type BoardPreset struct {
	Name string `json:"name"`
	// Mode of games on this board, see match.Mode.
	Mode string `json:"mode"`
	// The empty board, see board.Board.Encode.
	Layout string `json:"layout"`
}
