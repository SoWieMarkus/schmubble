package seeders

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type LevelSeeder struct {
	levels []models.Level
}

func NewLevelSeeder(levels []models.Level) *LevelSeeder {
	return &LevelSeeder{
		levels: levels,
	}
}

func (s *LevelSeeder) Seed(ctx context.Context, db *db.Database) error {
	tableName := models.Level{}.TableName()
	transaction, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err := transaction.Rollback(); err != nil && err != sql.ErrTxDone {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()

	// Clear the existing bots
	if _, err = transaction.Exec("DELETE FROM " + tableName); err != nil {
		return err
	}

	// Insert new bots
	for _, level := range s.levels {
		if err = transaction.Insert(&level); err != nil {
			return err
		}
	}
	return transaction.Commit()
}
