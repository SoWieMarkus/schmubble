package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestSchmubbleParticipant_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name                 string
		existingParticipants []any
		newParticipant       SchmubbleParticipant
		wantError            bool
	}{
		{
			name: "Unique constraint satisfied - new player",
			existingParticipants: []any{
				&SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: SchmubbleParticipant{GameID: 1, ParticipantID: 2, IsBot: false},
			wantError:      false,
		},
		{
			name: "Unique constraint satisfied - new bot - same id as player",
			existingParticipants: []any{
				&SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: true},
			wantError:      false,
		},
		{
			name:                 "Unique constraint satisfied - none exisiting participants",
			existingParticipants: []any{},
			newParticipant:       SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			wantError:            false,
		},
		{
			name: "Unique constraint satisfied - different game",
			existingParticipants: []any{
				&SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: SchmubbleParticipant{GameID: 2, ParticipantID: 1, IsBot: false},
			wantError:      false,
		},
		{
			name: "Unique constraint violated - same player and game",
			existingParticipants: []any{
				&SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			},
			newParticipant: SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false},
			wantError:      true,
		},
		{
			name: "Unique constraint violated - same bot and game",
			existingParticipants: []any{
				&SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: true},
			},
			newParticipant: SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: true},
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
				db.AddTable(SchmubbleParticipant{}),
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

func TestSchmubbleGame_States(t *testing.T) {
	tests := []struct {
		name                     string
		game                     SchmubbleGame
		expectedIsOver           bool
		expectedIsRunning        bool
		expectedIsAbandoned      bool
		expectedIsWaitingToStart bool
	}{
		{
			name: "Game is over (started, !active)",
			game: SchmubbleGame{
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
			game: SchmubbleGame{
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
			game: SchmubbleGame{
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
			game: SchmubbleGame{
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

func TestSchmubbleGame_StateChangeMethods(t *testing.T) {
	tests := []struct {
		name            string
		method          func(g *SchmubbleGame)
		expectedActive  bool
		expectedStarted bool
	}{
		{
			name:            "SetAbandon",
			method:          (*SchmubbleGame).SetAbandon,
			expectedActive:  false,
			expectedStarted: false,
		},
		{
			name:            "SetRunning",
			method:          (*SchmubbleGame).SetRunning,
			expectedActive:  true,
			expectedStarted: true,
		},
		{
			name:            "SetOver",
			method:          (*SchmubbleGame).SetOver,
			expectedActive:  false,
			expectedStarted: true,
		},
		{
			name:            "SetWaitingForParticipants",
			method:          (*SchmubbleGame).SetWaitingForParticipants,
			expectedActive:  true,
			expectedStarted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := &SchmubbleGame{}
			tt.method(game)
			if game.Active != tt.expectedActive {
				t.Errorf("After %s, Active = %v; want %v", tt.name, game.Active, tt.expectedActive)
			}
			if game.Started != tt.expectedStarted {
				t.Errorf("After %s, Started = %v; want %v", tt.name, game.Started, tt.expectedStarted)
			}
		})
	}
}

func TestSchmubbleGame_StateChangeCorrectStates(t *testing.T) {
	game := &SchmubbleGame{}

	game.SetAbandon()
	if !game.IsAbandoned() {
		t.Errorf("After SetAbandon, expected game to be abandoned")
	}

	game.SetRunning()
	if !game.IsRunning() {
		t.Errorf("After SetRunning, expected game to be running")
	}

	game.SetOver()
	if !game.IsOver() {
		t.Errorf("After SetOver, expected game to be over")
	}

	game.SetWaitingForParticipants()
	if !game.IsWaitingForParticipants() {
		t.Errorf("After SetWaitingForParticipants, expected game to be waiting for participants")
	}
}

func TestGameParticipant_IsActive(t *testing.T) {
	tests := []struct {
		name           string
		participant    SchmubbleParticipant
		expectedActive bool
	}{
		{
			name: "Forfeited participant",
			participant: SchmubbleParticipant{
				Forfeited:    true,
				InviteStatus: SchmubbleParticipantInviteAccepted,
			},
			expectedActive: false,
		},
		{
			name: "Declined participant",
			participant: SchmubbleParticipant{
				Forfeited:    false,
				InviteStatus: SchmubbleParticipantInviteDeclined,
			},
			expectedActive: false,
		},
		{
			name: "Pending participant",
			participant: SchmubbleParticipant{
				Forfeited:    false,
				InviteStatus: SchmubbleParticipantInvitePending,
			},
			expectedActive: false,
		},
		{
			name: "Accepted participant",
			participant: SchmubbleParticipant{
				Forfeited:    false,
				InviteStatus: SchmubbleParticipantInviteAccepted,
			},
			expectedActive: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.participant.IsActive() != tt.expectedActive {
				t.Errorf("IsActive() = %v; want %v", tt.participant.IsActive(), tt.expectedActive)
			}
		})
	}
}
