package models

import "github.com/SoWieMarkus/schmubble/server/internal/db"

type GameParticipant struct {
	// The ID of the game
	GameID int64 `db:"game_id,primarykey"`
	// The ID of the participant (user or bot)
	ParticipantID int64 `db:"participant_id,primarykey"`
	// Indicates if the participant is a bot
	IsBot bool `db:"is_bot,primarykey"`
	// The score of the participant in the game
	Score int `db:"score"`
	// Indicates if the participant accepted the game invitation
	Accepted bool `db:"accepted"`
	// Indicates if the participant has forfeited the game
	Forfeited bool `db:"forfeited"`
	// The order in which the participant takes their turn
	TurnOrder int `db:"turn_order"`
	// Current rack of letters for the participant
	Rack []byte `db:"rack"`
}

func (GameParticipant) TableName() string {
	return "game_participants"
}

func (GameParticipant) Indexes() []db.Index {
	return []db.Index{}
}
