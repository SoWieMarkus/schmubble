package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresBotRepository_NewPostgresBotRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresBotRepository(&db)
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
		botId         int64
		wantErr       bool
	}{
		{
			name: "bot exists",
			exisitingBots: []any{
				// Will automatically assign ID 1
				&models.Bot{Name: "botone"},
				// Will automatically assign ID 2
				&models.Bot{Name: "bottwo"},
			},
			botId:   1,
			wantErr: false,
		},
		{
			name: "bot does not exist",
			exisitingBots: []any{
				// Will automatically assign ID 1
				&models.Bot{Name: "botone"},
				// Will automatically assign ID 2
				&models.Bot{Name: "bottwo"},
			},
			botId:   999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			botRepository := NewPostgresBotRepository(&db)

			if err := db.Insert(tt.exisitingBots...); err != nil {
				t.Fatalf("Failed to insert test bots: %v", err)
			}

			bot, err := botRepository.GetBotByID(tt.botId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, got = %v", tt.wantErr, err)
			}
			if tt.wantErr && bot != nil {
				t.Fatalf("Expected to get nil bot, but got: %+v", bot)
			}
			if !tt.wantErr && bot == nil {
				t.Fatalf("Didn't expect nil bot, but got: %+v", bot)
			}

			if tt.wantErr {
				return
			}

			if bot.ID != tt.botId {
				t.Fatalf("expected bot_id = %v, got = %v", tt.botId, bot.ID)
			}
		})
	}
}
