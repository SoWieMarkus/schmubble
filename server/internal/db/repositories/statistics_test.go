package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresStatisticsRepository_FindByUserId(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	statisticsRepo := NewPostgresStatisticsRepository(&db)

	// Insert test statistics
	stats := &models.Statistics{UserID: 1}
	if err := db.Insert(stats); err != nil {
		t.Fatalf("failed to insert test statistics: %v", err)
	}

	// Retrieve statistics by user ID
	retrievedStats, err := statisticsRepo.FindByUserID(1)
	if err != nil {
		t.Fatalf("failed to retrieve statistics: %v", err)
	}
	if retrievedStats == nil {
		t.Fatal("expected statistics to be found, but got nil")
	}
	if retrievedStats.UserID != 1 {
		t.Errorf("retrieved statistics do not match expected values: %+v", retrievedStats)
	}

	// Test for non-existing user ID
	nonExistentStats, err := statisticsRepo.FindByUserID(999)
	if err == nil {
		t.Fatal("expected error for non-existing user ID, but got nil")
	}
	if nonExistentStats != nil {
		t.Fatal("expected nil for non-existing user ID, but got statistics")
	}
}
