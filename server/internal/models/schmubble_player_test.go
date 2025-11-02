package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestSchmubblePlayer_UniqueConstraint(t *testing.T) {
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
