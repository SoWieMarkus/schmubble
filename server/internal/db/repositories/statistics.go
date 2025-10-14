package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type StatisticsRepository interface {
	Create(userID int64) (*models.Statistics, error)
}

type PostgresStatisticsRepository struct {
	DB *db.Database
}

func NewPostgresStatisticsRepository(db *db.Database) *PostgresStatisticsRepository {
	return &PostgresStatisticsRepository{DB: db}
}

func (r *PostgresStatisticsRepository) Create(userID int64) (*models.Statistics, error) {
	stats := &models.Statistics{
		UserID: userID,
	}
	if err := r.DB.Insert(stats); err != nil {
		return nil, err
	}
	return stats, nil
}
