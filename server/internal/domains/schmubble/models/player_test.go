package models

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPlayer_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name            string
		existingPlayers []any
		newPlayer       Player
		wantError       bool
	}{
		{
			name:            "No existing players",
			existingPlayers: []any{},
			newPlayer:       Player{PlayerID: 1, Bot: false, GameID: 1},
			wantError:       false,
		},
		{
			name: "Player in another game",
			existingPlayers: []any{
				&Player{PlayerID: 1, Bot: false, GameID: 2},
			},
			newPlayer: Player{PlayerID: 1, Bot: false, GameID: 1},
			wantError: false,
		},
		{
			name: "Bot with same ID in same game",
			existingPlayers: []any{
				&Player{PlayerID: 1, Bot: true, GameID: 1},
			},
			newPlayer: Player{PlayerID: 1, Bot: false, GameID: 1},
			wantError: false,
		},
		{
			name: "Duplicate player in same game",
			existingPlayers: []any{
				&Player{PlayerID: 1, Bot: false, GameID: 1},
			},
			newPlayer: Player{PlayerID: 1, Bot: false, GameID: 1},
			wantError: true,
		},
		{
			name: "Duplicate bot",
			existingPlayers: []any{
				&Player{PlayerID: 1, Bot: true, GameID: 1},
			},
			newPlayer: Player{PlayerID: 1, Bot: true, GameID: 1},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			if err := db.CreateTable(
				db.AddTable(Player{}),
			); err != nil {
				t.Fatalf("Failed to create table: %v", err)
			}

			// Insert existing players into the database
			if err := db.Insert(tt.existingPlayers...); err != nil {
				t.Fatalf("Failed to insert existing players: %v", err)
			}

			// Attempt to insert the new player
			err := db.Insert(&tt.newPlayer)
			if (err != nil) != tt.wantError {
				t.Errorf("Inserting player %v, got error: %v, want error: %v", tt.newPlayer, err, tt.wantError)
			}
		})
	}
}

func TestPlayer_GetID(t *testing.T) {
	player := Player{PlayerID: 42}
	if player.GetID() != 42 {
		t.Errorf("Expected GetID to return 42, got %d", player.GetID())
	}
}

func TestPlayer_IsBot(t *testing.T) {
	player := Player{Bot: true}
	if !player.IsBot() {
		t.Errorf("Expected IsBot to return true, got false")
	}

	player.Bot = false
	if player.IsBot() {
		t.Errorf("Expected IsBot to return false, got true")
	}
}

func TestPlayer_SetRack_GetRack(t *testing.T) {
	player := Player{}
	expectedRack := tiles.Rack{tiles.Tile{Letter: 'A', Score: 1}, tiles.Tile{Letter: 'B', Score: 3}}

	player.SetRack(expectedRack)
	actualRack := player.GetRack()

	if !reflect.DeepEqual(expectedRack, actualRack) {
		t.Errorf("Expected rack %v, got %v", expectedRack, actualRack)
	}
}

func TestPlayer_SetTurnOrder_GetTurnOrder(t *testing.T) {
	player := Player{TurnOrder: 0}

	player.SetTurnOrder(3)
	if player.GetTurnOrder() != 3 {
		t.Errorf("Expected GetTurnOrder to return 3, got %d", player.GetTurnOrder())
	}
}

func TestPlayer_Forfeit_IsActive(t *testing.T) {
	player := Player{Active: true, InviteStatus: PlayerInviteAccepted}

	if !player.IsActive() {
		t.Errorf("Expected IsActive to return true, got false")
	}

	player.Forfeit()
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}
}

func TestPlayer_IsActive(t *testing.T) {
	player := Player{Active: true, InviteStatus: PlayerInviteAccepted}
	if !player.IsActive() {
		t.Errorf("Expected IsActive to return true, got false")
	}

	player = Player{Active: false, InviteStatus: PlayerInviteAccepted}
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}

	player = Player{Active: false, InviteStatus: PlayerInvitePending}
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}

	player = Player{Active: false, InviteStatus: PlayerInviteDeclined}
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}
}

func TestPlayer_Ready(t *testing.T) {
	player := Player{InviteStatus: PlayerInviteAccepted}
	if !player.Ready() {
		t.Errorf("Expected Ready to return true, got false")
	}

	player.InviteStatus = PlayerInvitePending
	if player.Ready() {
		t.Errorf("Expected Ready to return false, got true")
	}
}

func TestPlayer_AddScore_GetScore(t *testing.T) {
	player := Player{Score: 10}

	player.AddScore(5)
	if player.GetScore() != 15 {
		t.Errorf("Expected GetScore to return 15, got %d", player.GetScore())
	}

	player.AddScore(-3)
	if player.GetScore() != 12 {
		t.Errorf("Expected GetScore to return 12, got %d", player.GetScore())
	}
}
