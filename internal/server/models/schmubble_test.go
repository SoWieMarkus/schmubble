package models

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func TestGame_States(t *testing.T) {
	tests := []struct {
		name            string
		game            SchmubbleGame
		state           schmubble.GameState
		expectedActive  bool
		expectedStarted bool
	}{
		{
			name: "Game is completed",
			game: SchmubbleGame{
				Active:  false,
				Started: false,
			},
			state:           schmubble.GameStateCompleted,
			expectedActive:  false,
			expectedStarted: true,
		},
		{
			name: "Game is in progress",
			game: SchmubbleGame{
				Active:  false,
				Started: false,
			},
			state:           schmubble.GameStateInProgress,
			expectedActive:  true,
			expectedStarted: true,
		},
		{
			name: "Game is abandoned",
			game: SchmubbleGame{
				Active:  true,
				Started: true,
			},
			state:           schmubble.GameStateAbandoned,
			expectedActive:  false,
			expectedStarted: false,
		},
		{
			name: "Game is waiting for players",
			game: SchmubbleGame{
				Active:  false,
				Started: false,
			},
			state:           schmubble.GameStateWaitingForPlayers,
			expectedActive:  true,
			expectedStarted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.game.SetState(tt.state)
			if tt.game.Active != tt.expectedActive {
				t.Errorf("After setting state to %s, Active = %v; want %v", tt.state, tt.game.Active, tt.expectedActive)
			}
			if tt.game.Started != tt.expectedStarted {
				t.Errorf("After setting state to %s, Started = %v; want %v", tt.state, tt.game.Started, tt.expectedStarted)
			}
			if tt.game.GetState() != tt.state {
				t.Errorf("GetState() = %v; want %v", tt.game.GetState(), tt.state)
			}
		})
	}
}

func TestGame_GetBag_SetBag(t *testing.T) {
	originalBag := tiles.Bag{
		{Letter: 'A', Score: 1},
		{Letter: 'B', Score: 3},
		{Letter: 'C', Score: 3},
	}
	game := SchmubbleGame{}

	game.SetBag(originalBag)

	if game.Bag != originalBag.Encode() {
		t.Errorf("Bag not set correctly, got %v; want %v", game.Bag, originalBag.Encode())
	}

	if !reflect.DeepEqual(game.GetBag(), originalBag) {
		t.Errorf("GetBag() = %v; want %v", game.GetBag(), originalBag)
	}
}

func TestGame_GetID(t *testing.T) {
	game := SchmubbleGame{ID: 42}
	if game.GetID() != 42 {
		t.Errorf("GetID() = %d; want %d", game.GetID(), 42)
	}
}

func TestGame_GetCurrentPlayerIndex_SetCurrentPlayerIndex(t *testing.T) {
	game := SchmubbleGame{}
	game.SetCurrentPlayerIndex(2)

	if game.CurrentTurnIndex != 2 {
		t.Errorf("CurrentTurnIndex not set correctly, got %d; want %d", game.CurrentTurnIndex, 2)
	}
	if game.GetCurrentPlayerIndex() != 2 {
		t.Errorf("GetCurrentPlayerIndex() = %d; want %d", game.GetCurrentPlayerIndex(), 2)
	}
}

func TestGame_GetBoard(t *testing.T) {
	game := SchmubbleGame{
		Board: nil,
	}

	defaultBoard, err := board.Default()
	if err != nil {
		t.Fatalf("Failed to create default board: %v", err)
	}
	if !reflect.DeepEqual(game.GetBoard(), defaultBoard) {
		t.Errorf("GetBoard() = %v; want %v", game.GetBoard(), defaultBoard)
	}
	boardPattern := ".......\n.......\n.......\n.......\n.......\n.......\n......."
	game.Board = &boardPattern
	gameBoard := game.GetBoard()
	if gameBoard == nil {
		t.Fatalf("GetBoard() = nil; want non-nil")
	}
	expectedBoard, err := board.FromString(boardPattern)
	if err != nil {
		t.Fatalf("Failed to create expected board: %v", err)
	}
	if !reflect.DeepEqual(gameBoard, expectedBoard) {
		t.Errorf("GetBoard() = %v; want %v", gameBoard, expectedBoard)
	}
}

func TestMove_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name          string
		existingMoves []any
		newMove       SchmubbleMove
		wantError     bool
	}{
		{
			name: "new move with non exisiting turn number for gameID",
			existingMoves: []any{
				&SchmubbleMove{GameID: 1, TurnNumber: 1},
			},
			newMove: SchmubbleMove{GameID: 1, TurnNumber: 2},
		},
		{
			name: "new move with existing turn number for gameID",
			existingMoves: []any{
				&SchmubbleMove{GameID: 1, TurnNumber: 1},
			},
			newMove:   SchmubbleMove{GameID: 1, TurnNumber: 1},
			wantError: true,
		},
		{
			name: "new move with existing turn number for different gameID",
			existingMoves: []any{
				&SchmubbleMove{GameID: 1, TurnNumber: 1},
			},
			newMove:   SchmubbleMove{GameID: 2, TurnNumber: 1},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			if err := db.CreateTable(
				db.AddTable(SchmubbleMove{}),
			); err != nil {
				t.Fatalf("Failed to create table: %v", err)
			}

			// Insert existing moves into the database
			if err := db.Insert(tt.existingMoves...); err != nil {
				t.Fatalf("Failed to insert existing moves: %v", err)
			}

			// Attempt to insert the new move
			err := db.Insert(&tt.newMove)
			if (err != nil) != tt.wantError {
				t.Errorf("Inserting move %v, got error: %v, want error: %v", tt.newMove, err, tt.wantError)
			}
		})
	}
}

func TestMove_SetTurnNumber_GetTurnNumber(t *testing.T) {
	move := SchmubbleMove{
		GameID:     1,
		TurnNumber: 0,
	}

	move.SetTurnNumber(5)

	if move.GetTurnNumber() != 5 {
		t.Errorf("GetTurnNumber() = %d; want %d", move.GetTurnNumber(), 5)
	}

	if move.TurnNumber != 5 {
		t.Errorf("TurnNumber field = %d; want %d", move.TurnNumber, 5)
	}
}

func TestMove_GetPayload(t *testing.T) {
	move := SchmubbleMove{
		GameID: 1,
		Data:   "example",
	}

	expected := "example"
	if move.GetPayload() != expected {
		t.Errorf("GetPayload() = %s; want %s", move.GetPayload(), expected)
	}
}

func TestMove_GetType(t *testing.T) {
	move := SchmubbleMove{
		GameID: 1,
		Type:   schmubble.MoveTypeExchange,
	}

	expectedType := schmubble.MoveTypeExchange
	if move.GetType() != expectedType {
		t.Errorf("GetType() = %s; want %s", move.GetType(), expectedType)
	}
}

func TestPlayer_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name            string
		existingPlayers []any
		newPlayer       SchmubblePlayer
		wantError       bool
	}{
		{
			name:            "No existing players",
			existingPlayers: []any{},
			newPlayer:       SchmubblePlayer{PlayerID: 1, Bot: false, GameID: 1},
			wantError:       false,
		},
		{
			name: "Player in another game",
			existingPlayers: []any{
				&SchmubblePlayer{PlayerID: 1, Bot: false, GameID: 2},
			},
			newPlayer: SchmubblePlayer{PlayerID: 1, Bot: false, GameID: 1},
			wantError: false,
		},
		{
			name: "Bot with same ID in same game",
			existingPlayers: []any{
				&SchmubblePlayer{PlayerID: 1, Bot: true, GameID: 1},
			},
			newPlayer: SchmubblePlayer{PlayerID: 1, Bot: false, GameID: 1},
			wantError: false,
		},
		{
			name: "Duplicate player in same game",
			existingPlayers: []any{
				&SchmubblePlayer{PlayerID: 1, Bot: false, GameID: 1},
			},
			newPlayer: SchmubblePlayer{PlayerID: 1, Bot: false, GameID: 1},
			wantError: true,
		},
		{
			name: "Duplicate bot",
			existingPlayers: []any{
				&SchmubblePlayer{PlayerID: 1, Bot: true, GameID: 1},
			},
			newPlayer: SchmubblePlayer{PlayerID: 1, Bot: true, GameID: 1},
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
				db.AddTable(SchmubblePlayer{}),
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
	player := SchmubblePlayer{PlayerID: 42}
	if player.GetID() != 42 {
		t.Errorf("Expected GetID to return 42, got %d", player.GetID())
	}
}

func TestPlayer_IsBot(t *testing.T) {
	player := SchmubblePlayer{Bot: true}
	if !player.IsBot() {
		t.Errorf("Expected IsBot to return true, got false")
	}

	player.Bot = false
	if player.IsBot() {
		t.Errorf("Expected IsBot to return false, got true")
	}
}

func TestPlayer_SetRack_GetRack(t *testing.T) {
	player := SchmubblePlayer{}
	expectedRack := tiles.Rack{tiles.Tile{Letter: 'A', Score: 1}, tiles.Tile{Letter: 'B', Score: 3}}

	player.SetRack(expectedRack)
	actualRack := player.GetRack()

	if !reflect.DeepEqual(expectedRack, actualRack) {
		t.Errorf("Expected rack %v, got %v", expectedRack, actualRack)
	}
}

func TestPlayer_SetTurnOrder_GetTurnOrder(t *testing.T) {
	player := SchmubblePlayer{TurnOrder: 0}

	player.SetTurnOrder(3)
	if player.GetTurnOrder() != 3 {
		t.Errorf("Expected GetTurnOrder to return 3, got %d", player.GetTurnOrder())
	}
}

func TestPlayer_Forfeit_IsActive(t *testing.T) {
	player := SchmubblePlayer{Active: true, InviteStatus: PlayerInviteAccepted}

	if !player.IsActive() {
		t.Errorf("Expected IsActive to return true, got false")
	}

	player.Forfeit()
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}
}

func TestPlayer_IsActive(t *testing.T) {
	player := SchmubblePlayer{Active: true, InviteStatus: PlayerInviteAccepted}
	if !player.IsActive() {
		t.Errorf("Expected IsActive to return true, got false")
	}

	player = SchmubblePlayer{Active: false, InviteStatus: PlayerInviteAccepted}
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}

	player = SchmubblePlayer{Active: false, InviteStatus: PlayerInvitePending}
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}

	player = SchmubblePlayer{Active: false, InviteStatus: PlayerInviteDeclined}
	if player.IsActive() {
		t.Errorf("Expected IsActive to return false, got true")
	}
}

func TestPlayer_Ready(t *testing.T) {
	player := SchmubblePlayer{InviteStatus: PlayerInviteAccepted}
	if !player.Ready() {
		t.Errorf("Expected Ready to return true, got false")
	}

	player.InviteStatus = PlayerInvitePending
	if player.Ready() {
		t.Errorf("Expected Ready to return false, got true")
	}
}

func TestPlayer_AddScore_GetScore(t *testing.T) {
	player := SchmubblePlayer{Score: 10}

	player.AddScore(5)
	if player.GetScore() != 15 {
		t.Errorf("Expected GetScore to return 15, got %d", player.GetScore())
	}

	player.AddScore(-3)
	if player.GetScore() != 12 {
		t.Errorf("Expected GetScore to return 12, got %d", player.GetScore())
	}
}
