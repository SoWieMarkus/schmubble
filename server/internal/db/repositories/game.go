package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type GameRepository interface {
	Repository[models.Game]
	FindByCreatorID(creatorID int64) ([]models.Game, error)
}

type PostgresGameRepository struct {
	*PostgresRepository[models.Game]
}

func NewPostgresGameRepository(db *db.Database) *PostgresGameRepository {
	return &PostgresGameRepository{
		PostgresRepository: NewPostgresRepository[models.Game](db),
	}
}

// Get all games created by a specific user
func (r *PostgresGameRepository) FindByCreatorID(creatorID int64) ([]models.Game, error) {
	var games []models.Game
	tableName := models.Game{}.TableName()
	_, err := r.DB.Select(&games, "SELECT * FROM "+tableName+" WHERE creator_id = $1", creatorID)
	if err != nil {
		return nil, err
	}
	return games, nil
}
