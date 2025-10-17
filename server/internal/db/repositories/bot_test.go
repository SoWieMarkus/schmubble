package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresBotRepository_FindById(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	botRepository := NewPostgresBotRepository(&db)

	if err := db.CreateTable(db.AddTable(models.Bot{})); err != nil {
		t.Fatalf("failed to create Bot table: %v", err)
	}

	// Insert test bots
	bots := []any{
		&models.Bot{ID: 1, Name: "BotOne", Difficulty: models.BotDifficultyEasy},
	}
	if err := db.Insert(bots...); err != nil {
		t.Fatalf("failed to insert test bots: %v", err)
	}

	// Valid bot ID
	bot, err := botRepository.FindById(1)
	if err != nil {
		t.Fatalf("failed to find bot by ID: %v", err)
	}
	if bot == nil {
		t.Fatalf("expected to find bot, but got nil")
	}
	if bot.ID != 1 || bot.Name != "BotOne" || bot.Difficulty != models.BotDifficultyEasy {
		t.Errorf("retrieved bot does not match expected values: %+v", bot)
	}

	// Invalid bot ID
	bot, err = botRepository.FindById(999)
	if err == nil {
		t.Fatalf("expected error for non-existing bot ID, but got nil")
	}
	if bot != nil {
		t.Fatalf("expected nil for non-existing bot ID, but got: %+v", bot)
	}
}
