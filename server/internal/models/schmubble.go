package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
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
	// Board pattern that is used for this game
	Board *string `db:"board" json:"board"`
}

func (SchmubbleGame) TableName() string {
	return "schmubble_games"
}

func (SchmubbleGame) Indexes() []db.Index {
	return []db.Index{}
}

// Implementing the game.Game interface for SchmubbleGame

func (g *SchmubbleGame) SetState(state game.GameState) {
	switch state {
	case game.GameStateAbandoned:
		g.Active = false
		g.Started = false
	case game.GameStateCompleted:
		g.Active = false
		g.Started = true
	case game.GameStateInProgress:
		g.Active = true
		g.Started = true
	case game.GameStateWaitingForPlayers:
		g.Active = true
		g.Started = false
	}
}

func (g SchmubbleGame) GetState() game.GameState {
	if !g.Started && !g.Active {
		return game.GameStateAbandoned
	}
	if g.Started && !g.Active {
		return game.GameStateCompleted
	}
	if g.Started && g.Active {
		return game.GameStateInProgress
	}
	return game.GameStateWaitingForPlayers
}

func (g SchmubbleGame) GetBag() game.Bag {
	bag, err := game.DecodeBag(g.Bag)
	if err != nil {
		panic("failed to decode tile bag: " + err.Error())
	}
	return bag
}

func (g *SchmubbleGame) SetBag(bag game.Bag) {
	g.Bag = bag.Encode()
}

// Convert the board string to a board.Board instance
func (g SchmubbleGame) GetBoard() *board.Board {
	if g.Board == nil {
		defaultBoard, err := board.Default()
		if err != nil {
			panic("failed to load default board: " + err.Error())
		}
		return defaultBoard
	}

	b, err := board.FromString(*g.Board)
	if err != nil {
		panic("failed to load board from string: " + err.Error())
	}
	return b
}

func (g SchmubbleGame) GetCurrentPlayerIndex() int {
	return g.CurrentTurnIndex
}

func (g *SchmubbleGame) SetCurrentPlayerIndex(index int) {
	g.CurrentTurnIndex = index
}

func (g SchmubbleGame) GetID() int64 {
	return g.ID
}

type SchmubblePlayerInviteStatus string

const (
	// Player has accepted the game invitation
	SchmubblePlayerInviteAccepted SchmubblePlayerInviteStatus = "accepted"
	// Player has not yet accepted the game invitation
	SchmubblePlayerInvitePending SchmubblePlayerInviteStatus = "pending"
	// Player has declined the game invitation
	SchmubblePlayerInviteDeclined SchmubblePlayerInviteStatus = "declined"
)

type SchmubblePlayer struct {
	// The ID of the game
	GameID int64 `db:"game_id,primarykey" json:"gameID"`
	// The ID of the player (user or bot)
	PlayerID int64 `db:"player_id,primarykey" json:"playerID"`
	// Indicates if the player is a bot
	Bot bool `db:"bot,primarykey" json:"bot"`
	// The score of the player in the game
	Score int `db:"score" json:"score"`
	// Can be "pending", "accepted", or "declined"
	InviteStatus SchmubblePlayerInviteStatus `db:"invite_status" json:"inviteStatus"`
	// Indicates if the player has forfeited the game
	Forfeited bool `db:"forfeited" json:"forfeited"`
	// The order in which the player takes their turn
	TurnOrder int `db:"turn_order" json:"turnOrder"`
	// Current rack of letters for the player
	Rack string `db:"rack" json:"-"`
}

func (p SchmubblePlayer) GetID() int64 {
	return p.PlayerID
}

func (p SchmubblePlayer) IsBot() bool {
	return p.Bot
}

// Implementing the game.Player interface for SchmubblePlayer
func (p SchmubblePlayer) GetRack() game.Rack {
	rack, err := game.DecodeRack(p.Rack)
	if err != nil {
		panic("failed to decode player rack: " + err.Error())
	}
	return rack
}

func (p *SchmubblePlayer) SetRack(rack game.Rack) {
	p.Rack = rack.Encode()
}

func (p SchmubblePlayer) Ready() bool {
	return p.InviteStatus == SchmubblePlayerInviteAccepted
}

func (p SchmubblePlayer) HasForfeited() bool {
	return p.Forfeited
}

func (p *SchmubblePlayer) SetForfeited() {
	p.Forfeited = true
}

func (p *SchmubblePlayer) SetTurnOrder(order int) {
	p.TurnOrder = order
}

func (p SchmubblePlayer) GetTurnOrder() int {
	return p.TurnOrder
}

func (p SchmubblePlayer) GetScore() int {
	return p.Score
}

func (p *SchmubblePlayer) AddScore(points int) {
	p.Score += points
}

func (SchmubblePlayer) TableName() string {
	return "schmubble_players"
}

func (SchmubblePlayer) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_players_game_id",
			ColumnNames: []string{"game_id", "player_id", "bot"},
			Unique:      true,
		},
	}
}

type SchmubbleMove struct {
	ID int64 `db:"id,primarykey,autoincrement" json:"id"`
	// Game that this move belongs to
	GameID int64 `db:"game_id" json:"gameID"`
	// The player who made the move
	PlayerID int64 `db:"player_id" json:"playerID"`
	// Indicates if the player is a bot
	Bot bool `db:"bot" json:"bot"`
	// Turn number of the move in the game
	TurnNumber int `db:"turn_number" json:"turnNumber"`
	// Type of move, can be "play", "pass", "exchange", or "forfeit"
	Type game.MoveType `db:"move_type" json:"type"`
	// Data associated with the move (e.g., played tiles and their positions)
	Data string `db:"move_data" json:"data"`
	// Timestamp when the move was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

func (s SchmubbleMove) GetType() game.MoveType {
	return s.Type
}

func (s SchmubbleMove) GetPayload() string {
	return s.Data
}

func (s *SchmubbleMove) SetTurnNumber(turnNumber int) {
	s.TurnNumber = turnNumber
}

func (s SchmubbleMove) GetTurnNumber() int {
	return s.TurnNumber
}

func (SchmubbleMove) TableName() string {
	return "schmubble_moves"
}

func (SchmubbleMove) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_moves_game_id",
			ColumnNames: []string{"game_id", "player_id", "bot", "turn_number"},
			Unique:      true,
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
