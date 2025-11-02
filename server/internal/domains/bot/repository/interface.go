package repository

import "github.com/SoWieMarkus/schmubble/server/internal/domains/bot/models"

type Repository interface {
	GetBotById(id int64) (*models.Bot, error)
}
