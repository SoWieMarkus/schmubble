package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type GameRepository interface {
	GetGameByID(gameID int64) (*models.Game, error)
	GetGamesByCreatorID(creatorID int64) ([]*models.Game, error)
	GetGameParticipants(gameID int64) ([]*models.GameParticipant, error)
	GetGameMoves(gameID int64) ([]*models.GameMove, error)
}

type PostgresGameRepository struct {
	db *db.Database
}

func NewPostgresGameRepository(db *db.Database) *PostgresGameRepository {
	if err := db.CreateTable(
		db.AddTable(models.Game{}),
		db.AddTable(models.GameParticipant{}),
		db.AddTable(models.GameMove{}),
	); err != nil {
		panic(err)
	}

	return &PostgresGameRepository{db: db}
}
