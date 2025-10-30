package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/core/game"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestSchmubblePlayer_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name                 string
		existingParticipants []any
		newParticipant       SchmubblePlayer
		wantError            bool
	}{
		{
			name: "Unique constraint satisfied - new player",
			existingParticipants: []any{
				&SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: false},
			},
			newParticipant: SchmubblePlayer{GameID: 1, PlayerID: 2, Bot: false},
			wantError:      false,
		},
		{
			name: "Unique constraint satisfied - new bot - same id as player",
			existingParticipants: []any{
				&SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: false},
			},
			newParticipant: SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: true},
			wantError:      false,
		},
		{
			name:                 "Unique constraint satisfied - none exisiting player",
			existingParticipants: []any{},
			newParticipant:       SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: false},
			wantError:            false,
		},
		{
			name: "Unique constraint satisfied - different game",
			existingParticipants: []any{
				&SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: false},
			},
			newParticipant: SchmubblePlayer{GameID: 2, PlayerID: 1, Bot: false},
			wantError:      false,
		},
		{
			name: "Unique constraint violated - same player and game",
			existingParticipants: []any{
				&SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: false},
			},
			newParticipant: SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: false},
			wantError:      true,
		},
		{
			name: "Unique constraint violated - same bot and game",
			existingParticipants: []any{
				&SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: true},
			},
			newParticipant: SchmubblePlayer{GameID: 1, PlayerID: 1, Bot: true},
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			// Create the GamePlayer table
			if err := db.CreateTable(
				db.AddTable(SchmubblePlayer{}),
			); err != nil {
				t.Fatalf("Failed to create GamePlayer table: %v", err)
			}

			// Seed the database with existing players
			if err := db.Insert(tt.existingParticipants...); err != nil {
				t.Fatalf("Failed to insert existing players: %v", err)
			}

			// Check if inserting a new player violates the unique constraint
			err := db.Insert(&tt.newParticipant)
			if (err != nil) != tt.wantError {
				t.Errorf("Insert() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestSchmubbleGame_States(t *testing.T) {
	tests := []struct {
		name            string
		game            SchmubbleGame
		state           game.GameState
		expectedActive  bool
		expectedStarted bool
	}{
		{
			name: "Game is completed",
			game: SchmubbleGame{
				Active:  false,
				Started: false,
			},
			state:           game.GameStateCompleted,
			expectedActive:  false,
			expectedStarted: true,
		},
		{
			name: "Game is in progress",
			game: SchmubbleGame{
				Active:  false,
				Started: false,
			},
			state:           game.GameStateInProgress,
			expectedActive:  true,
			expectedStarted: true,
		},
		{
			name: "Game is abandoned",
			game: SchmubbleGame{
				Active:  true,
				Started: true,
			},
			state:           game.GameStateAbandoned,
			expectedActive:  false,
			expectedStarted: false,
		},
		{
			name: "Game is waiting for players",
			game: SchmubbleGame{
				Active:  false,
				Started: false,
			},
			state:           game.GameStateWaitingForPlayers,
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
