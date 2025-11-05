package repository

import (
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/level/models"
)

type Repository interface {
	GetAllLevels(language dictionary.LanguageCode) ([]models.Level, error)
	GetLevelByID(id int64) (*models.Level, error)
	GetResultByUserIDandLevelID(userID int64, levelID int64) (*models.Result, error)
	UpsertResult(result *models.Result) error
}
