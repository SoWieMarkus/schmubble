package repositories

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type GameRepository interface {
	CreateGame(game *models.Game, participants []models.GameParticipant) error
	GetActiveGamesCountByCreatorId(creatorId int64) int64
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
	// Nil checks to avoid panic of db.Insert()
	if game == nil {
		return fmt.Errorf("passed nil pointer as game")
	}

	for _, participant := range participants {
		if participant == nil {
			return fmt.Errorf("passed nil pointer as participant")
		}
	}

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

func (r *PostgresGameRepository) GetNumberOfCreatedGamesByUserId(userID int64) int64 {
	tableName := models.Game{}.TableName()
	count, err := r.db.SelectInt("SELECT COUNT(*) FROM "+tableName+" WHERE creator_id = $1 AND active = $2", userID, true)
	if err != nil {
		slog.Error("failed to count created games", "error", err)
		return 0
	}
	return count
}
