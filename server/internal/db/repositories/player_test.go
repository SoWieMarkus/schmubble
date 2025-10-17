package repositories

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresPlayerRepository_FindByUserId(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	playerRepo := NewPostgresPlayerRepository(&db)
	if err := db.CreateTable(db.AddTable(models.Player{})); err != nil {
		t.Fatalf("failed to create existing table: %v", err)
	}

	// Insert a test player
	testPlayer := &models.Player{UserID: 1, DisplayName: "Test Player"}
	if err := db.Insert(testPlayer); err != nil {
		t.Fatalf("failed to insert test player: %v", err)
	}

	// Retrieve the player
	retrievedPlayer, err := playerRepo.FindByUserId(1)
	if err != nil {
		t.Fatalf("failed to retrieve player: %v", err)
	}
	if retrievedPlayer == nil {
		t.Fatal("expected player to be found, but got nil")
	}
	if !reflect.DeepEqual(retrievedPlayer, testPlayer) {
		t.Errorf("expected player %+v, but got %+v", testPlayer, retrievedPlayer)
	}

	// Test for non-existing player
	nonExistentPlayer, err := playerRepo.FindByUserId(999)
	if err == nil {
		t.Fatal("expected error for non-existing player, but got nil")
	}
	if nonExistentPlayer != nil {
		t.Fatal("expected nil for non-existing player, but got a player")
	}
}
