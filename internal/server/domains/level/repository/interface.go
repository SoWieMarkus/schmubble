package repository

import (
	"github.com/SoWieMarkus/schmubble/internal/server/domains/level/models"
)

type Repository interface {
	GetLevelByID(levelID int64) (*models.Level, error)
	GetResultByUserIDandLevelID(userID int64, levelID int64) (*models.Result, error)
	UpsertResult(result *models.Result) error
}
