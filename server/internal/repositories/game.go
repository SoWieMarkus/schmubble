package repositories

import (
	"database/sql"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type GameRepository interface {
	CreateGame(game *models.Game, participants []*models.GameParticipant) error
	GetGameInivitationsByUserId(userID int64) ([]*models.Game, error)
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

func (r *PostgresGameRepository) CreateGame(game *models.Game, participants []*models.GameParticipant) error {
	transaction, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err := transaction.Rollback(); err != nil && err != sql.ErrTxDone {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()

	if err := transaction.Insert(game); err != nil {
		return err
	}
	for _, participant := range participants {
		participant.GameID = game.ID
		if err := transaction.Insert(participant); err != nil {
			return err
		}
	}
	return transaction.Commit()
}
