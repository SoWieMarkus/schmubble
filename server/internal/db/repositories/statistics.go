package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type StatisticsRepository interface {
	Repository[models.Statistics]
	FindByUserID(userID int64) (*models.Statistics, error)
}

type PostgresStatisticsRepository struct {
	*PostgresRepository[models.Statistics]
}

func NewPostgresStatisticsRepository(db *db.Database) *PostgresStatisticsRepository {
	return &PostgresStatisticsRepository{
		PostgresRepository: NewPostgresRepository[models.Statistics](db),
	}
}

func (r *PostgresStatisticsRepository) FindByUserID(userID int64) (*models.Statistics, error) {
	var stats models.Statistics
	tableName := models.Statistics{}.TableName()
	err := r.DB.SelectOne(&stats, "SELECT * FROM "+tableName+" WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}
