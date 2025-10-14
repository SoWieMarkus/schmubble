package repositories

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresStatisticsRepository_Create(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	expectedStats := &models.Statistics{
		UserID:           1,
		GamesPlayed:      0,
		GamesWon:         0,
		GamesLost:        0,
		GamesDrawn:       0,
		GamesForfeited:   0,
		BestWord:         nil,
		BestWordScore:    nil,
		BestWordDate:     nil,
		BestGameScore:    nil,
		BestGameDate:     nil,
		AverageMoveScore: 0,
		AverageGameScore: 0,
		CurrentWinStreak: 0,
		LongestWinStreak: 0,
		Bingos:           0,
	}

	statsRepo := NewPostgresStatisticsRepository(&db)
	if err := db.CreateTable(db.AddTable(models.Statistics{})); err != nil {
		t.Fatalf("failed to create existing table: %v", err)
	}

	// Create the statistics
	stats, err := statsRepo.Create(expectedStats.UserID)
	if err != nil {
		t.Fatalf("failed to create statistics: %v", err)
	}

	if !reflect.DeepEqual(stats, expectedStats) {
		t.Errorf("expected statistics %+v, but got %+v", expectedStats, stats)
	}

	// Verify statistics are actually in the database
	var retrievedStats *models.Statistics
	err = db.SelectOne(&retrievedStats, "SELECT * FROM "+models.Statistics{}.TableName()+" WHERE user_id = $1", expectedStats.UserID)
	if err != nil {
		t.Fatalf("failed to retrieve statistics from database: %v", err)
	}
	if !reflect.DeepEqual(retrievedStats, expectedStats) {
		t.Errorf("expected statistics %+v, but got %+v", expectedStats, retrievedStats)
	}
}
