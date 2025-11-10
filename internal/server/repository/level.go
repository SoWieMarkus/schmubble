package repository

import (
	"database/sql"
	"errors"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Level interface {
	GetLevel(number int, language language.Code) (*models.Level, error)
	GetResult(userID int64, levelNumber int, language language.Code) (*models.LevelResult, error)
	GetAllLevels(language language.Code) ([]models.Level, error)
	GetAllResultsByUserID(userID int64, language language.Code) ([]models.LevelResult, error)
}

type levelRepository struct {
	db *db.Database
}

func NewLevelRepository(db *db.Database) Level {
	if db.CreateTable(
		db.AddTable(models.Level{}),
		db.AddTable(models.LevelResult{}),
		db.AddTable(models.LevelStatistics{}),
	) != nil {
		panic("failed to create levels table")
	}

	return &levelRepository{
		db: db,
	}
}

func (r *levelRepository) GetLevel(number int, language language.Code) (*models.Level, error) {
	var level models.Level
	err := r.db.SelectOne(&level, "SELECT * FROM "+models.Level{}.TableName()+" WHERE number = $1 AND language = $2", number, language)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &level, nil
}

func (r *levelRepository) GetResult(userID int64, levelNumber int, language language.Code) (*models.LevelResult, error) {
	var result models.LevelResult
	err := r.db.SelectOne(&result, "SELECT * FROM "+models.LevelResult{}.TableName()+" WHERE user_id = $1 AND level_number = $2 AND language = $3", userID, levelNumber, language)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *levelRepository) GetAllLevels(language language.Code) ([]models.Level, error) {
	var levels []models.Level
	_, err := r.db.Select(&levels, "SELECT * FROM "+models.Level{}.TableName()+" WHERE language = $1 ORDER BY number", language)
	if err != nil {
		return nil, err
	}
	return levels, nil
}

func (r *levelRepository) GetAllResultsByUserID(userID int64, language language.Code) ([]models.LevelResult, error) {
	var results []models.LevelResult
	_, err := r.db.Select(&results, "SELECT * FROM "+models.LevelResult{}.TableName()+" WHERE user_id = $1 AND language = $2 ORDER BY level_number", userID, language)
	if err != nil {
		return nil, err
	}
	return results, nil
}
