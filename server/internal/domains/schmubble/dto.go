package schmubble

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/core/tiles"
)

type CreateGameOptions struct {
	Players []struct {
		IsBot bool  `validate:"required" json:"isBot"`
		ID    int64 `validate:"required" json:"id"`
	} `validate:"required,min=1,max=3" json:"players"`
	Language dictionary.LanguageCode `validate:"required"`
}

type InvitedPlayer struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	IsBot  bool   `json:"isBot"`
}

type Invitation struct {
	GameID        int64                   `json:"gameId"`
	InviterID     int64                   `json:"inviterId"`
	InviterName   string                  `json:"inviterName"`
	InviterAvatar string                  `json:"inviterAvatar"`
	InvitedAt     time.Time               `json:"invitedAt"`
	Language      dictionary.LanguageCode `json:"language"`
	Players       []InvitedPlayer         `json:"players"`
}

type SchmubblePlayerDTO struct {
	PlayerID  int64  `json:"id"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	IsBot     bool   `json:"isBot"`
	RackSize  int    `json:"rackSize"`
	TurnOrder int    `json:"turnOrder"`
}

type SchmubbleGameDTO struct {
	ID        int64                `json:"id"`
	Board     string               `json:"board"`
	State     schmubble.GameState  `json:"state"`
	Rack      []tiles.Tile         `json:"rack"`
	Opponents []SchmubblePlayerDTO `json:"opponents"`
}
