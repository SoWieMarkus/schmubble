package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type PlayerRepository interface {
	Repository[models.Player]
	FindByUserId(userID int64) (*models.Player, error)
}

type PostgresPlayerRepository struct {
	*PostgresRepository[models.Player]
}

func NewPostgresPlayerRepository(db *db.Database) *PostgresPlayerRepository {
	return &PostgresPlayerRepository{
		PostgresRepository: NewPostgresRepository[models.Player](db),
	}
}

// Retrieve a player by their associated user ID
func (r *PostgresPlayerRepository) FindByUserId(userID int64) (*models.Player, error) {
	var player models.Player
	tableName := models.Player{}.TableName()
	err := r.DB.SelectOne(&player, "SELECT * FROM "+tableName+" WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	return &player, nil
}
