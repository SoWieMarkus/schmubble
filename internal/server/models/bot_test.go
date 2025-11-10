package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
)

func TestBot_UniqueConstraint(t *testing.T) {
	tests := []struct {
		name         string
		existingBots []any
		newBot       Bot
		wantError    bool
	}{
		{
			name: "Unique constraint satisfied - new bot",
			existingBots: []any{
				&Bot{ID: 1, Name: "BotOne"},
			},
			newBot:    Bot{ID: 2, Name: "BotTwo"},
			wantError: false,
		},
		{
			name: "Unique constraint violated - same bot ID",
			existingBots: []any{
				&Bot{ID: 1, Name: "BotOne"},
			},
			newBot:    Bot{ID: 1, Name: "BotOne"},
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
				db.AddTable(Bot{}),
			); err != nil {
				t.Fatalf("Failed to create table: %v", err)
			}

			// Insert existing bots into the database
			if err := db.Insert(tt.existingBots...); err != nil {
				t.Fatalf("Failed to insert existing bots: %v", err)
			}

			// Attempt to insert the new bot
			err := db.Insert(&tt.newBot)
			if (err != nil) != tt.wantError {
				t.Errorf("Inserting bot %v, got error: %v, want error: %v", tt.newBot.Name, err, tt.wantError)
			}
		})
	}
}
