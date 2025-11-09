package repository

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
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

	// Check that the postgres repository implements the Repository interface
	var _ Repository = repo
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
				&models.Bot{ID: 1, Name: "botone"},
				&models.Bot{ID: 2, Name: "bottwo"},
			},
			botID:       1,
			expectedBot: &models.Bot{ID: 1, Name: "botone"},
		},
		{
			name: "bot does not exist",
			exisitingBots: []any{
				&models.Bot{ID: 1, Name: "botone"},
				&models.Bot{ID: 2, Name: "bottwo"},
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

func TestPostgresBotRepository_GetAllBots(t *testing.T) {
	tests := []struct {
		name          string
		exisitingBots []any
		expectedBots  []models.Bot
	}{
		{
			name: "multiple bots exist",
			exisitingBots: []any{
				&models.Bot{ID: 1, Name: "botone"},
				&models.Bot{ID: 2, Name: "bottwo"},
			},
			expectedBots: []models.Bot{
				{ID: 1, Name: "botone"},
				{ID: 2, Name: "bottwo"},
			},
		},
		{
			name:          "no bots exist",
			exisitingBots: []any{},
			expectedBots:  []models.Bot{},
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

			bots, err := botRepository.GetAllBots()
			if err != nil {
				t.Fatalf("GetAllBots() returned error: %v", err)
			}

			if !reflect.DeepEqual(bots, tt.expectedBots) {
				t.Errorf("GetAllBots() = %+v, want %+v", bots, tt.expectedBots)
			}
		})
	}
}
