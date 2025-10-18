package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

type mockTable struct {
	ID int64 `db:"id"`
}

func (mockTable) TableName() string {
	return "mock_table"
}

func (mockTable) Indexes() []db.Index {
	return []db.Index{}
}

func TestPostgresRepository_NewPostgresRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresRepository[mockTable](&db)
	if repo == nil {
		t.Fatal("failed to create repository")
	}

	if !db.TableExists(mockTable{}) {
		t.Fatal("mock_table does not exist")
	}
}
