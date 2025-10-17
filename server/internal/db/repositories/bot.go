package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type BotRepository interface {
	Repository[models.Bot]
	FindById(botID int64) (*models.Bot, error)
}

type PostgresBotRepository struct {
	*PostgresRepository[models.Bot]
}

func NewPostgresBotRepository(db *db.Database) *PostgresBotRepository {
	return &PostgresBotRepository{
		PostgresRepository: NewPostgresRepository[models.Bot](db),
	}
}

func (r *PostgresBotRepository) FindById(botID int64) (*models.Bot, error) {
	var bot models.Bot
	tableName := models.Bot{}.TableName()
	err := r.DB.SelectOne(&bot, "SELECT * FROM "+tableName+" WHERE id = $1", botID)
	if err != nil {
		return nil, err
	}
	return &bot, nil
}
