package repository

import "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"

type Repository interface {
	GetBotByID(id int64) (*models.Bot, error)
	GetAllBots() ([]models.Bot, error)
}
