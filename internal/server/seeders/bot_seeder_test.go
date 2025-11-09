package seeders

import (
	"context"
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	botmodel "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
)

func Test_NewBotSeeder(t *testing.T) {
	bots := []botmodel.Bot{
		{ID: 1, Name: "Chester", TargetScore: 15, Avatar: "chester"},
		{ID: 2, Name: "Luna", TargetScore: 20, Avatar: "luna"},
	}
	seeder := NewBotSeeder(bots)
	if seeder == nil {
		t.Fatalf("Expected non-nil seeder")
	}
	if !reflect.DeepEqual(seeder.bots, bots) {
		t.Errorf("Expected bots %v, got %v", bots, seeder.bots)
	}
	// Check that BotSeeder implements db.Seeder interface
	var _ db.Seeder = seeder
}

func TestBotSeeder_Seed(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	if err := db.CreateTable(
		db.AddTable(botmodel.Bot{}),
	); err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	// Validate that bots are seeded correctly initially
	bots := []botmodel.Bot{
		{ID: 1, Name: "Chester", TargetScore: 15, Avatar: "chester"},
		{ID: 2, Name: "Luna", TargetScore: 20, Avatar: "default"},
		{ID: 3, Name: "Fridolin", TargetScore: 20, Avatar: "fridolin"},
	}
	seeder := NewBotSeeder(bots)

	if err := seeder.Seed(context.Background(), &db); err != nil {
		t.Fatalf("Seed failed: %v", err)
	}

	var storedBots []botmodel.Bot
	if _, err := db.Select(&storedBots, "SELECT * FROM "+botmodel.Bot{}.TableName()+" ORDER BY id"); err != nil {
		t.Fatalf("Failed to select bots: %v", err)
	}
	if !reflect.DeepEqual(storedBots, bots) {
		t.Errorf("Expected bots %v, got %v", bots, storedBots)
	}

	updatedBots := []botmodel.Bot{
		// Changed avatar of Chester
		{ID: 1, Name: "Chester", TargetScore: 15, Avatar: "default"},
		// Removed Luna
		{ID: 3, Name: "Fridolin", TargetScore: 25, Avatar: "fridolin"},
	}
	seeder = NewBotSeeder(updatedBots)

	if err := seeder.Seed(context.Background(), &db); err != nil {
		t.Fatalf("Seed failed: %v", err)
	}

	var storedBotsAfterUpdate []botmodel.Bot
	if _, err := db.Select(&storedBotsAfterUpdate, "SELECT * FROM "+botmodel.Bot{}.TableName()+" ORDER BY id"); err != nil {
		t.Fatalf("Failed to select bots: %v", err)
	}
	if !reflect.DeepEqual(storedBotsAfterUpdate, updatedBots) {
		t.Errorf("Expected bots %v, got %v", updatedBots, storedBotsAfterUpdate)
	}
}

func TestBotSeeder_Seed_Integration(t *testing.T) {
	bots, err := bots.GetAllBots()
	if err != nil {
		t.Fatalf("Failed to get all bots: %v", err)
	}
	seeder := NewBotSeeder(bots)

	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	if err := db.CreateTable(
		db.AddTable(botmodel.Bot{}),
	); err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	if err := seeder.Seed(context.Background(), &db); err != nil {
		t.Fatalf("Seed failed: %v", err)
	}

	var storedBots []botmodel.Bot
	if _, err := db.Select(&storedBots, "SELECT * FROM "+botmodel.Bot{}.TableName()+" ORDER BY id"); err != nil {
		t.Fatalf("Failed to select bots: %v", err)
	}
	if !reflect.DeepEqual(storedBots, bots) {
		t.Errorf("Expected bots %v, got %v", bots, storedBots)
	}
}
