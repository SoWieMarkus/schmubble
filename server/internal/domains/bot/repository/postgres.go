package repository

import (
	"database/sql"
	"errors"

	"github.com/SoWieMarkus/schmubble/server/internal/domains/bot/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
)

type PostgresRepository struct {
	db *db.Database
}

func NewPostgresRepository(db *db.Database) *PostgresRepository {
	// Ensure the bots table exists
	if err := db.CreateTable(
		db.AddTable(models.Bot{}),
	); err != nil {
		panic(err)
	}

	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetBotById(id int64) (*models.Bot, error) {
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
