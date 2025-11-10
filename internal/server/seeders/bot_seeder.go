package seeders

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type BotSeeder struct {
	bots []models.Bot
}

func NewBotSeeder(bots []models.Bot) *BotSeeder {
	return &BotSeeder{
		bots: bots,
	}
}

func (s *BotSeeder) Seed(ctx context.Context, db *db.Database) error {
	tableName := models.Bot{}.TableName()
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
	for _, bot := range s.bots {
		if err = transaction.Insert(&bot); err != nil {
			return err
		}
	}
	return transaction.Commit()
}
