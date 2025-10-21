package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestGameParticipant_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name                 string
		existingParticipants []any
		newParticipant       GameParticipant
		wantError            bool
	}{
		{
			name: "Unique constraint satisfied - new player",
			existingParticipants: []any{
				&GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: GameParticipant{GameID: 1, ParticipantID: 2, IsBot: false},
			wantError:      false,
		},
		{
			name: "Unique constraint satisfied - new bot - same id as player",
			existingParticipants: []any{
				&GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: GameParticipant{GameID: 1, ParticipantID: 1, IsBot: true},
			wantError:      false,
		},
		{
			name:                 "Unique constraint satisfied - none exisiting participants",
			existingParticipants: []any{},
			newParticipant:       GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			wantError:            false,
		},
		{
			name: "Unique constraint satisfied - different game",
			existingParticipants: []any{
				&GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: GameParticipant{GameID: 2, ParticipantID: 1, IsBot: false},
			wantError:      false,
		},
		{
			name: "Unique constraint violated - same player and game",
			existingParticipants: []any{
				&GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			wantError:      true,
		},
		{
			name: "Unique constraint violated - same bot and game",
			existingParticipants: []any{
				&GameParticipant{GameID: 1, ParticipantID: 1, IsBot: true},
			},
			newParticipant: GameParticipant{GameID: 1, ParticipantID: 1, IsBot: true},
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			// Create the GameParticipant table
			if err := db.CreateTable(
				db.AddTable(GameParticipant{}),
			); err != nil {
				t.Fatalf("Failed to create GameParticipant table: %v", err)
			}

			// Seed the database with existing participants
			if err := db.Insert(tt.existingParticipants...); err != nil {
				t.Fatalf("Failed to insert existing participants: %v", err)
			}

			// Check if inserting a new participant violates the unique constraint
			err := db.Insert(&tt.newParticipant)
			if (err != nil) != tt.wantError {
				t.Errorf("Insert() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestGame_States(t *testing.T) {
	tests := []struct {
		name                     string
		game                     Game
		expectedIsOver           bool
		expectedIsRunning        bool
		expectedIsAbandoned      bool
		expectedIsWaitingToStart bool
	}{
		{
			name: "Game is over (started, !active)",
			game: Game{
				Active:  false,
				Started: true,
			},
			expectedIsOver:           true,
			expectedIsRunning:        false,
			expectedIsAbandoned:      false,
			expectedIsWaitingToStart: false,
		},
		{
			name: "Game is running (started, active)",
			game: Game{
				Active:  true,
				Started: true,
			},
			expectedIsOver:           false,
			expectedIsRunning:        true,
			expectedIsAbandoned:      false,
			expectedIsWaitingToStart: false,
		},
		{
			name: "Game is abandoned (!started, !active)",
			game: Game{
				Active:  false,
				Started: false,
			},
			expectedIsOver:           false,
			expectedIsRunning:        false,
			expectedIsAbandoned:      true,
			expectedIsWaitingToStart: false,
		},
		{
			name: "Game is waiting for player (!started, active)",
			game: Game{
				Active:  true,
				Started: false,
			},
			expectedIsOver:           false,
			expectedIsRunning:        false,
			expectedIsAbandoned:      false,
			expectedIsWaitingToStart: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.game.IsOver() != tt.expectedIsOver {
				t.Errorf("IsOver() = %v, expected %v", tt.game.IsOver(), tt.expectedIsOver)
			}
			if tt.game.IsRunning() != tt.expectedIsRunning {
				t.Errorf("IsRunning() = %v, expected %v", tt.game.IsRunning(), tt.expectedIsRunning)
			}
			if tt.game.IsAbandoned() != tt.expectedIsAbandoned {
				t.Errorf("IsAbandoned() = %v, expected %v", tt.game.IsAbandoned(), tt.expectedIsAbandoned)
			}
			if tt.game.IsWaitingForParticipants() != tt.expectedIsWaitingToStart {
				t.Errorf("IsWaitingForParticipants() = %v, expected %v", tt.game.IsWaitingForParticipants(), tt.expectedIsWaitingToStart)
			}
		})
	}
}
