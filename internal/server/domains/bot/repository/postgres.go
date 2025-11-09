package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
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

// --- Implementation of Repository interface ---

func (r *PostgresRepository) GetBotByID(id int64) (*models.Bot, error) {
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

func (r *PostgresRepository) GetBotsByIDs(ids []int64) ([]models.Bot, error) {
	if len(ids) == 0 {
		return []models.Bot{}, nil
	}

	var bots []models.Bot
	tableName := models.Bot{}.TableName()

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))

	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf("SELECT * FROM %s WHERE id IN (%s)", tableName, strings.Join(placeholders, ","))
	_, err := r.db.Select(&bots, query, args...)
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	return bots, nil
}

func (r *PostgresRepository) GetAllBots() ([]models.Bot, error) {
	var bots []models.Bot
	tableName := models.Bot{}.TableName()
	_, err := r.db.Select(&bots, "SELECT * FROM "+tableName+" ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	return bots, nil
}
