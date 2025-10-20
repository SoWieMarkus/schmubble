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
