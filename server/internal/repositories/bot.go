package repositories

import (
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type BotRepository interface {
	GetBotById(id int64) *models.Bot
	BotWithIdExists(botId int64) bool
}

type PostgresBotRepository struct {
	db *db.Database
}

func NewPostgresBotRepository(db *db.Database) *PostgresBotRepository {
	// Ensure the bots table exists
	if err := db.CreateTable(
		db.AddTable(models.Bot{}),
	); err != nil {
		panic(err)
	}
	return &PostgresBotRepository{db: db}
}

func (r *PostgresBotRepository) GetBotById(id int64) *models.Bot {
	var bot models.Bot
	tableName := models.Bot{}.TableName()
	if err := r.db.SelectOne(&bot, "SELECT * FROM "+tableName+" WHERE id = $1", id); err != nil {
		slog.Error("failed to get bot by id", "error", err)
		return nil
	}
	return &bot
}

func (r *PostgresBotRepository) BotWithIdExists(botId int64) bool {
	var count int
	tableName := models.Bot{}.TableName()
	if err := r.db.SelectOne(&count, "SELECT COUNT(*) FROM "+tableName+" WHERE id = $1", botId); err != nil {
		slog.Error("failed to check if bot with id exists", "error", err)
		return false
	}
	return count > 0
}
