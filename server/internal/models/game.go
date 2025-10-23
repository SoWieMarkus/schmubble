package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type GameStatus string

type Game struct {
	// Unique identifier for the game
	ID int64 `db:"id,primarykey,autoincrement" json:"id"`
	// Flags to indicate current state of the game.
	// Active means if the game is currently still ongoing.
	// Started indicates if the game has ever been started.
	// active	| started	| state
	// --------------------------------
	// false	| false  	| abandoned
	// false 	| true		| game is over
	// true 	| false		| waiting for participants
	// true		| true		| running
	Active  bool `db:"active" json:"active"`
	Started bool `db:"started" json:"started"`
	// ID of the user who created the game
	CreatorID int64 `db:"creator_id" json:"creatorID"`
	// Timestamp when the game was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	// Language of the game (e.g., "en", "de")
	Language dictionary.LanguageCode `db:"language" json:"language"`
	// Board used in the game. Nil if default board is used
	Board *string `db:"board" json:"board"`
	// Current turn number
	Turn int `db:"turn" json:"turn"`
	// Index of the current participant
	CurrentParticipant int64 `db:"current_participant" json:"currentParticipant"`
	// Remaining tiles in the bag
	TileBag []byte `db:"tile_bag" json:"-"`
}

func (Game) TableName() string {
	return "games"
}

func (Game) Indexes() []db.Index {
	return []db.Index{}
}

func (g *Game) IsOver() bool {
	return g.Started && !g.Active
}

func (g *Game) IsWaitingForParticipants() bool {
	return !g.Started && g.Active
}

func (g *Game) IsRunning() bool {
	return g.Started && g.Active
}

func (g *Game) IsAbandoned() bool {
	return !g.Started && !g.Active
}

type GameParticipantInviteStatus string

const (
	// Participant has accepted the game invitation
	GameParticipantInviteAccepted GameParticipantInviteStatus = "accepted"
	// Participant has not yet accepted the game invitation
	GameParticipantInvitePending GameParticipantInviteStatus = "pending"
	// Participant has declined the game invitation
	GameParticipantInviteDeclined GameParticipantInviteStatus = "declined"
)

type GameParticipant struct {
	// The ID of the game
	GameID int64 `db:"game_id,primarykey" json:"gameID"`
	// The ID of the participant (user or bot)
	ParticipantID int64 `db:"participant_id,primarykey" json:"participantID"`
	// Indicates if the participant is a bot
	IsBot bool `db:"is_bot,primarykey" json:"isBot"`
	// The score of the participant in the game
	Score int `db:"score" json:"score"`
	// Can be "pending", "accepted", or "declined"
	InviteStatus GameParticipantInviteStatus `db:"invite_status" json:"inviteStatus"`
	// Indicates if the participant has forfeited the game
	Forfeited bool `db:"forfeited" json:"forfeited"`
	// The order in which the participant takes their turn
	TurnOrder int `db:"turn_order" json:"turnOrder"`
	// Current rack of letters for the participant
	Rack []byte `db:"rack" json:"-"`
}

func (GameParticipant) TableName() string {
	return "game_participants"
}

func (GameParticipant) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_participants_game_id",
			ColumnNames: []string{"game_id", "participant_id", "is_bot"},
			Unique:      true,
		},
	}
}

type GameMoveType string

const (
	// Type of the move when a player plays tiles on the board
	GameMoveTypePlay GameMoveType = "play"
	// Type of the move when a player passes their turn
	GameMoveTypePass GameMoveType = "pass"
	// Type of the move when a player exchanges tiles from their rack
	GameMoveTypeExchange GameMoveType = "exchange"
	// Type of the move when a player forfeits the game
	GameMoveTypeForfeit GameMoveType = "forfeit"
)

type GameMove struct {
	// Game that this move belongs to
	GameID int64 `db:"game_id,primarykey" json:"gameID"`
	// The turn number of the move
	Turn int `db:"turn,primarykey" json:"turn"`
	// The participant who made the move
	ParticipantID int64 `db:"participant_id" json:"participantID"`
	// Type of move, can be "play", "pass", "exchange", or "forfeit"
	Type GameMoveType `db:"move_type" json:"type"`
	// Data associated with the move (e.g., played tiles and their positions)
	Data []byte `db:"move_data" json:"data"`
	// Timestamp when the move was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

func (GameMove) TableName() string {
	return "game_moves"
}

func (GameMove) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_moves_game_id",
			ColumnNames: []string{"game_id"},
		},
	}
}

type GameWithCreator struct {
	Game
	CreatorDisplayName string `db:"creator_display_name" json:"creatorDisplayName"`
	CreatorAvatar      string `db:"creator_avatar" json:"creatorAvatar"`
	CreatorElo         int    `db:"creator_elo" json:"creatorElo"`
	CreatorOnline      bool   `db:"creator_online" json:"creatorOnline"`
}

type GameParticipantProfile struct {
	GameParticipant
	ParticipantDisplayName string `db:"participant_display_name" json:"participantDisplayName"`
	ParticipantAvatar      string `db:"participant_avatar" json:"participantAvatar"`
	ParticipantOnline      bool   `db:"participant_online" json:"participantOnline"`
}

type GameWithParticipantProfiles struct {
	Game
	Participants []GameParticipantProfile `json:"participants"`
}
