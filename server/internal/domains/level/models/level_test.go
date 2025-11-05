package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestLevel_UniqueConstraint(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	if err := db.CreateTable(
		db.AddTable(Level{}),
	); err != nil {
		t.Fatalf("Failed to create Level table: %v", err)
	}

	if err := db.Insert(&Level{
		Number:   1,
		Language: "en",
	}); err != nil {
		t.Fatalf("Failed to insert first level: %v", err)
	}
	if err := db.Insert(&Level{
		Number:   1,
		Language: "en",
	}); err == nil {
		t.Fatalf("Expected unique constraint violation when inserting second level, but insert succeeded")
	}
	if err := db.Insert(&Level{
		Number:   1,
		Language: "de",
	}); err != nil {
		t.Fatalf("Failed to insert third level with different language: %v", err)
	}
}
