package models

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/core/tiles"
)

func TestGame_States(t *testing.T) {
	tests := []struct {
		name            string
		game            Game
		state           schmubble.GameState
		expectedActive  bool
		expectedStarted bool
	}{
		{
			name: "Game is completed",
			game: Game{
				Active:  false,
				Started: false,
			},
			state:           schmubble.GameStateCompleted,
			expectedActive:  false,
			expectedStarted: true,
		},
		{
			name: "Game is in progress",
			game: Game{
				Active:  false,
				Started: false,
			},
			state:           schmubble.GameStateInProgress,
			expectedActive:  true,
			expectedStarted: true,
		},
		{
			name: "Game is abandoned",
			game: Game{
				Active:  true,
				Started: true,
			},
			state:           schmubble.GameStateAbandoned,
			expectedActive:  false,
			expectedStarted: false,
		},
		{
			name: "Game is waiting for players",
			game: Game{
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
	game := Game{}

	game.SetBag(originalBag)

	if game.Bag != originalBag.Encode() {
		t.Errorf("Bag not set correctly, got %v; want %v", game.Bag, originalBag.Encode())
	}

	if !reflect.DeepEqual(game.GetBag(), originalBag) {
		t.Errorf("GetBag() = %v; want %v", game.GetBag(), originalBag)
	}
}

func TestGame_GetID(t *testing.T) {
	game := Game{ID: 42}
	if game.GetID() != 42 {
		t.Errorf("GetID() = %d; want %d", game.GetID(), 42)
	}
}

func TestGame_GetCurrentPlayerIndex_SetCurrentPlayerIndex(t *testing.T) {
	game := Game{}
	game.SetCurrentPlayerIndex(2)

	if game.CurrentTurnIndex != 2 {
		t.Errorf("CurrentTurnIndex not set correctly, got %d; want %d", game.CurrentTurnIndex, 2)
	}
	if game.GetCurrentPlayerIndex() != 2 {
		t.Errorf("GetCurrentPlayerIndex() = %d; want %d", game.GetCurrentPlayerIndex(), 2)
	}
}

func TestGame_GetBoard(t *testing.T) {
	game := Game{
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
