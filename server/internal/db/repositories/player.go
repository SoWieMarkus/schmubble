package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type PlayerRepository interface {
	FindByUserId(userID int64) (*models.Player, error)
	Create(userID int64, displayName string) (*models.Player, error)
}

type PostgresPlayerRepository struct {
	DB *db.Database
}

func NewPostgresPlayerRepository(db *db.Database) *PostgresPlayerRepository {
	return &PostgresPlayerRepository{DB: db}
}

func (r *PostgresPlayerRepository) Create(userID int64, displayName string) (*models.Player, error) {
	player := &models.Player{
		UserID:      userID,
		DisplayName: displayName,
		AvatarID:    nil,
		Elo:         100,
		Online:      false,
	}
	if err := r.DB.Insert(player); err != nil {
		return nil, err
	}
	return player, nil
}

func (r *PostgresPlayerRepository) FindByUserId(userID int64) (*models.Player, error) {
	var player models.Player
	tableName := models.Player{}.TableName()
	err := r.DB.SelectOne(&player, "SELECT * FROM "+tableName+" WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	return &player, nil
}
