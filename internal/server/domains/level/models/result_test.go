package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
)

func TestResult_UniqueConstraints(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	result1 := Result{
		UserID:      1,
		LevelNumber: 1,
		Score:       100,
		Solution:    "solution1",
	}
	result2 := Result{
		UserID:      1,
		LevelNumber: 1,
		Score:       150,
		Solution:    "solution2",
	}

	if err := db.CreateTable(
		db.AddTable(Result{}),
	); err != nil {
		t.Fatalf("Failed to create Result table: %v", err)
	}

	if err := db.Insert(&result1); err != nil {
		t.Fatalf("Failed to insert first result: %v", err)
	}
	if err := db.Insert(&result2); err == nil {
		t.Fatalf("Expected unique constraint violation when inserting second result, but insert succeeded")
	}
}
