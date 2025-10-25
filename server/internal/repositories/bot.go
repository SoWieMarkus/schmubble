package repositories

import (
	"database/sql"
	"errors"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type BotRepository interface {
	GetBotById(id int64) (*models.Bot, error)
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

func (r *PostgresBotRepository) GetBotById(id int64) (*models.Bot, error) {
	var bot models.Bot
	tableName := models.Bot{}.TableName()
	err := r.db.SelectOne(&bot, "SELECT * FROM "+tableName+" WHERE id = $1", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bot, nil
}
