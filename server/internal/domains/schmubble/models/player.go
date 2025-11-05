package models

import (
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
)

type PlayerInviteStatus string

const (
	// Player has accepted the game invitation
	PlayerInviteAccepted PlayerInviteStatus = "accepted"
	// Player has not yet accepted the game invitation
	PlayerInvitePending PlayerInviteStatus = "pending"
	// Player has declined the game invitation
	PlayerInviteDeclined PlayerInviteStatus = "declined"
)

type Player struct {
	// The ID of the game
	GameID int64 `db:"game_id,primarykey" json:"gameID"`
	// The ID of the player (user or bot)
	PlayerID int64 `db:"player_id,primarykey" json:"playerID"`
	// Indicates if the player is a bot
	Bot bool `db:"bot,primarykey" json:"bot"`
	// The score of the player in the game
	Score int `db:"score" json:"score"`
	// Can be "pending", "accepted", or "declined"
	InviteStatus PlayerInviteStatus `db:"invite_status" json:"inviteStatus"`
	// Indicates if the player is active in the game
	Active bool `db:"active" json:"active"`
	// The order in which the player takes their turn
	TurnOrder int `db:"turn_order" json:"turnOrder"`
	// Current rack of letters for the player
	Rack string `db:"rack" json:"-"`
}

func (Player) TableName() string {
	return "schmubble_players"
}

func (Player) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_players_game_id",
			ColumnNames: []string{"game_id", "player_id", "bot"},
			Unique:      true,
		},
	}
}

// --- Implementing the schmubble.Player interface for SchmubblePlayer ---

func (p Player) GetID() int64 {
	return p.PlayerID
}

func (p Player) IsBot() bool {
	return p.Bot
}

func (p Player) GetRack() tiles.Rack {
	rack, err := tiles.DecodeRack(p.Rack)
	if err != nil {
		panic("failed to decode player rack: " + err.Error())
	}
	return rack
}

func (p *Player) SetRack(rack tiles.Rack) {
	p.Rack = rack.Encode()
}

func (p Player) Pending() bool {
	return p.InviteStatus == PlayerInvitePending
}

func (p Player) Ready() bool {
	return p.InviteStatus == PlayerInviteAccepted
}

func (p Player) IsActive() bool {
	return p.Active && p.InviteStatus == PlayerInviteAccepted
}

func (p *Player) Forfeit() {
	p.Active = false
}

func (p *Player) SetTurnOrder(order int) {
	p.TurnOrder = order
}

func (p Player) GetTurnOrder() int {
	return p.TurnOrder
}

func (p Player) GetScore() int {
	return p.Score
}

func (p *Player) AddScore(points int) {
	p.Score += points
}
