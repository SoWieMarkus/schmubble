package repository

import (
	"github.com/SoWieMarkus/schmubble/internal/server/domains/level/models"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type ResultRepository interface {
	GetResult(userID int64, levelNumber int, language language.Code) (*models.Result, error)
	UpsertResult(result *models.Result) error
}

type AssetRepository interface {
	GetLevel(number int, language language.Code) (*models.Level, error)
	GetAllLevels() ([]*models.Level, error)
}
