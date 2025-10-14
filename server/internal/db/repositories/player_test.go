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

func TestPostgresPlayerRepository_Create(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	expectedPlayer := &models.Player{UserID: 1, DisplayName: "New Player", Elo: 100, Online: false, AvatarID: nil}

	playerRepo := NewPostgresPlayerRepository(&db)
	if err := db.CreateTable(db.AddTable(models.Player{})); err != nil {
		t.Fatalf("failed to create existing table: %v", err)
	}

	// Create the player
	player, err := playerRepo.Create(1, "New Player")
	if err != nil {
		t.Fatalf("failed to create player: %v", err)
	}

	// Verify the returned player
	if !reflect.DeepEqual(expectedPlayer, player) {
		t.Errorf("expected player %+v, but got %+v", expectedPlayer, player)
	}

	// Verify player is actually in the database
	var retrievedPlayer *models.Player
	tableName := models.Player{}.TableName()
	err = db.SelectOne(&retrievedPlayer, "SELECT * FROM "+tableName+" WHERE user_id = $1", 1)
	if err != nil {
		t.Fatalf("failed to retrieve player from database: %v", err)
	}
	if !reflect.DeepEqual(expectedPlayer, retrievedPlayer) {
		t.Errorf("expected player %+v, but got %+v", expectedPlayer, retrievedPlayer)
	}

	// Test creating a player with an existing userID
	_, err = playerRepo.Create(1, "Duplicate Player")
	if err == nil {
		t.Fatal("expected error for duplicate player creation, but got nil")
	}

	// Verify that only one player exists in the database
	var count int
	err = db.SelectOne(&count, "SELECT COUNT(*) FROM players WHERE user_id = $1", 1)
	if err != nil {
		t.Fatalf("failed to count players in database: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 player, but got %d", count)
	}
}
