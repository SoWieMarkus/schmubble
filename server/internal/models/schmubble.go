package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type SchmubbleGame struct {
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
	// Index of the current participant
	CurrentTurnIndex int `db:"current_turn_index" json:"currentTurnIndex"`
	// Remaining tiles in the bag
	Bag string `db:"tile_bag" json:"-"`
}

func (SchmubbleGame) TableName() string {
	return "schmubble_games"
}

func (SchmubbleGame) Indexes() []db.Index {
	return []db.Index{}
}

func (g *SchmubbleGame) IsOver() bool {
	return g.Started && !g.Active
}

func (g *SchmubbleGame) IsWaitingForParticipants() bool {
	return !g.Started && g.Active
}

func (g *SchmubbleGame) IsRunning() bool {
	return g.Started && g.Active
}

func (g *SchmubbleGame) IsAbandoned() bool {
	return !g.Started && !g.Active
}

func (g *SchmubbleGame) SetAbandon() {
	g.Started = false
	g.Active = false
}

func (g *SchmubbleGame) SetRunning() {
	g.Started = true
	g.Active = true
}

func (g *SchmubbleGame) SetOver() {
	g.Started = true
	g.Active = false
}

func (g *SchmubbleGame) SetWaitingForParticipants() {
	g.Started = false
	g.Active = true
}

type SchmubbleParticipantInviteStatus string

const (
	// Participant has accepted the game invitation
	SchmubbleParticipantInviteAccepted SchmubbleParticipantInviteStatus = "accepted"
	// Participant has not yet accepted the game invitation
	SchmubbleParticipantInvitePending SchmubbleParticipantInviteStatus = "pending"
	// Participant has declined the game invitation
	SchmubbleParticipantInviteDeclined SchmubbleParticipantInviteStatus = "declined"
)

type SchmubbleParticipant struct {
	// The ID of the game
	GameID int64 `db:"game_id,primarykey" json:"gameID"`
	// The ID of the participant (user or bot)
	ParticipantID int64 `db:"participant_id,primarykey" json:"participantID"`
	// Indicates if the participant is a bot
	IsBot bool `db:"is_bot,primarykey" json:"isBot"`
	// The score of the participant in the game
	Score int `db:"score" json:"score"`
	// Can be "pending", "accepted", or "declined"
	InviteStatus SchmubbleParticipantInviteStatus `db:"invite_status" json:"inviteStatus"`
	// Indicates if the participant has forfeited the game
	Forfeited bool `db:"forfeited" json:"forfeited"`
	// The order in which the participant takes their turn
	TurnOrder int `db:"turn_order" json:"turnOrder"`
	// Current rack of letters for the participant
	Rack string `db:"rack" json:"-"`
}

func (SchmubbleParticipant) TableName() string {
	return "schmubble_participants"
}

func (SchmubbleParticipant) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_participants_game_id",
			ColumnNames: []string{"game_id", "participant_id", "is_bot"},
			Unique:      true,
		},
	}
}

func (gp *SchmubbleParticipant) IsActive() bool {
	return gp.InviteStatus == SchmubbleParticipantInviteAccepted && !gp.Forfeited
}

type SchmubbleMoveType string

const (
	// Type of the move when a player plays tiles on the board
	SchmubbleMoveTypePlay SchmubbleMoveType = "play"
	// Type of the move when a player passes their turn
	SchmubbleMoveTypePass SchmubbleMoveType = "pass"
	// Type of the move when a player exchanges tiles from their rack
	SchmubbleMoveTypeExchange SchmubbleMoveType = "exchange"
	// Type of the move when a player forfeits the game
	SchmubbleMoveTypeForfeit SchmubbleMoveType = "forfeit"
)

type SchmubbleMove struct {
	ID int64 `db:"id,primarykey,autoincrement" json:"id"`
	// Game that this move belongs to
	GameID int64 `db:"game_id" json:"gameID"`
	// The participant who made the move
	TurnOrderIndex int `db:"turn_order_index" json:"turnOrderIndex"`
	// Type of move, can be "play", "pass", "exchange", or "forfeit"
	Type SchmubbleMoveType `db:"move_type" json:"type"`
	// Data associated with the move (e.g., played tiles and their positions)
	Data string `db:"move_data" json:"data"`
	// Timestamp when the move was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

func (SchmubbleMove) TableName() string {
	return "schmubble_moves"
}

func (SchmubbleMove) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_moves_game_id",
			ColumnNames: []string{"game_id"},
		},
	}
}

type SchmubbleStatistics struct {
	// The ID of the user these statistics belong to
	UserID int64 `db:"user_id,primarykey" json:"userID"`
	// Total number of games played by the user
	GamesPlayed int `db:"games_played" json:"gamesPlayed"`
	// Total number of games won by the user
	GamesWon int `db:"games_won" json:"gamesWon"`
	// Total number of games lost by the user
	GamesLost int `db:"games_lost" json:"gamesLost"`
	// Total number of games that ended in a draw
	GamesDrawn int `db:"games_drawn" json:"gamesDrawn"`
	// Total number of games the user forfeited
	GamesForfeited int `db:"games_forfeited" json:"gamesForfeited"`
	// The best word played by the user and its score
	BestWord      *string    `db:"best_word" json:"bestWord"`
	BestWordScore *int       `db:"best_word_score" json:"bestWordScore"`
	BestWordDate  *time.Time `db:"best_word_date" json:"bestWordDate"`
	// The best game score achieved by the user and the date it was achieved
	BestGameScore *int       `db:"best_game_score" json:"bestGameScore"`
	BestGameDate  *time.Time `db:"best_game_date" json:"bestGameDate"`
	// Current and longest win streaks of the user
	CurrentWinStreak int `db:"current_win_streak" json:"currentWinStreak"`
	LongestWinStreak int `db:"longest_win_streak" json:"longestWinStreak"`
	// Total number of bingos achieved by the user
	Bingos int `db:"bingos" json:"bingos"`
	// Total number of points scored by the user across all games
	TotalPoints int64 `db:"total_points" json:"totalPoints"`
	// Total amount of words played by the user
	TotalWordsPlayed int `db:"total_words_played" json:"totalWordsPlayed"`
}

func (SchmubbleStatistics) TableName() string {
	return "schmubble_statistics"
}

func (SchmubbleStatistics) Indexes() []db.Index {
	return []db.Index{}
}

type SchmubbleGameWithCreator struct {
	SchmubbleGame
	Creator UserProfile `db:"creator" json:"creator"`
}
