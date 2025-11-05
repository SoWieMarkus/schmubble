package repository

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/domains/bot/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresBotRepository_NewPostgresBotRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresRepository(&db)
	if repo == nil {
		t.Fatal("Expected non-nil repository")
	}

	if repo.db != &db {
		t.Fatal("Expected repository db to be set correctly")
	}

	if !db.TableExists(models.Bot{}) {
		t.Fatal("Expected Bot table to be created")
	}
}

func TestPostgresBotRepository_GetBotByID(t *testing.T) {
	tests := []struct {
		name          string
		exisitingBots []any
		botID         int64
		expectedBot   *models.Bot
	}{
		{
			name: "bot exists",
			exisitingBots: []any{
				// Will automatically assign ID 1
				&models.Bot{Name: "botone"},
				// Will automatically assign ID 2
				&models.Bot{Name: "bottwo"},
			},
			botID:       1,
			expectedBot: &models.Bot{ID: 1, Name: "botone"},
		},
		{
			name: "bot does not exist",
			exisitingBots: []any{
				// Will automatically assign ID 1
				&models.Bot{Name: "botone"},
				// Will automatically assign ID 2
				&models.Bot{Name: "bottwo"},
			},
			botID:       999,
			expectedBot: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			botRepository := NewPostgresRepository(&db)

			if err := db.Insert(tt.exisitingBots...); err != nil {
				t.Fatalf("Failed to insert test bots: %v", err)
			}

			bot, err := botRepository.GetBotByID(tt.botID)
			if err != nil {
				t.Fatalf("GetBotByID() returned error: %v", err)
			}

			if !reflect.DeepEqual(bot, tt.expectedBot) {
				t.Errorf("GetBotByID() = %+v, want %+v", bot, tt.expectedBot)
			}
		})
	}
}
