package models

import (
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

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

// --- Implementing the schmubble.Player interface for SchmubblePlayer ---

func (p SchmubblePlayer) GetID() int64 {
	return p.PlayerID
}

func (p SchmubblePlayer) IsBot() bool {
	return p.Bot
}

func (p SchmubblePlayer) GetRack() tiles.Rack {
	rack, err := tiles.DecodeRack(p.Rack)
	if err != nil {
		panic("failed to decode player rack: " + err.Error())
	}
	return rack
}

func (p *SchmubblePlayer) SetRack(rack tiles.Rack) {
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
