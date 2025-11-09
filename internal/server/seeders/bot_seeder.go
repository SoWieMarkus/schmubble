package seeders

import (
	"context"
	"database/sql"
	"log/slog"

	botmodel "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type BotSeeder struct {
	bots []botmodel.Bot
}

func NewBotSeeder(bots []botmodel.Bot) *BotSeeder {
	return &BotSeeder{
		bots: bots,
	}
}

func (s *BotSeeder) Seed(ctx context.Context, db *db.Database) error {
	tableName := botmodel.Bot{}.TableName()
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
