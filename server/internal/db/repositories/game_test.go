package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresGameRepository_FindByCreatorID(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	gameRepo := NewPostgresGameRepository(&db)
	if err := db.CreateTable(db.AddTable(models.Game{})); err != nil {
		t.Fatalf("failed to create existing table: %v", err)
	}

	// Insert a test game
	games := []any{
		&models.Game{CreatorID: 1},
		&models.Game{CreatorID: 1},
		&models.Game{CreatorID: 2},
	}
	if err := db.Insert(games...); err != nil {
		t.Fatalf("failed to insert test games: %v", err)
	}

	// Retrieve games by creator ID 1
	retrievedGames, err := gameRepo.FindByCreatorID(1)
	if err != nil {
		t.Fatalf("failed to retrieve games: %v", err)
	}
	if len(retrievedGames) != 2 {
		t.Errorf("expected 2 games, but got %d", len(retrievedGames))
	}

	for _, game := range retrievedGames {
		if game.CreatorID != 1 {
			t.Errorf("expected CreatorID to be 1, but got %d", game.CreatorID)
		}
	}

	// Retrieve games by creator ID 2
	retrievedGames, err = gameRepo.FindByCreatorID(2)
	if err != nil {
		t.Fatalf("failed to retrieve games: %v", err)
	}
	if len(retrievedGames) != 1 {
		t.Errorf("expected 1 game, but got %d", len(retrievedGames))
	}
	if retrievedGames[0].CreatorID != 2 {
		t.Errorf("expected CreatorID to be 2, but got %d", retrievedGames[0].CreatorID)
	}

	// Retrieve games by non-existing creator ID
	retrievedGames, err = gameRepo.FindByCreatorID(999)
	if err != nil {
		t.Fatalf("failed to retrieve games: %v", err)
	}
	if len(retrievedGames) != 0 {
		t.Errorf("expected 0 games, but got %d", len(retrievedGames))
	}
}
