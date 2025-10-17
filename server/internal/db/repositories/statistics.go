package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type StatisticsRepository interface {
	Repository[models.Statistics]
}

type PostgresStatisticsRepository struct {
	*PostgresRepository[models.Statistics]
}

func NewPostgresStatisticsRepository(db *db.Database) *PostgresStatisticsRepository {
	return &PostgresStatisticsRepository{
		PostgresRepository: NewPostgresRepository[models.Statistics](db),
	}
}
