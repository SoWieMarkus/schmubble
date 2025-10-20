package repositories

import (
	"database/sql"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type GameRepository interface {
	CreateGame(game *models.Game, participants []models.GameParticipant) error
	GetActiveGamesCountByCreatorId(creatorId int64) int64
	GetParticipantsOfGame(gameId int64) []models.GameParticipant
	AbandonGame(gameId int64) error
	StartGame(gameId int64) error
	EndGame(gameId int64) error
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
	if slices.Contains(participants, nil) {
		return fmt.Errorf("passed nil pointer in participants slice")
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

	game.CreatedAt = time.Now()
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

func (r *PostgresGameRepository) GetActiveGamesCountByCreatorId(userID int64) int64 {
	tableName := models.Game{}.TableName()
	count, err := r.db.SelectInt("SELECT COUNT(*) FROM "+tableName+" WHERE creator_id = $1 AND active = $2", userID, true)
	if err != nil {
		slog.Error("failed to count active created games", "error", err)
		return 0
	}
	return count
}

func (r *PostgresGameRepository) GetParticipantsOfGame(gameId int64) []models.GameParticipant {
	var participants []models.GameParticipant
	if _, err := r.db.Select(&participants, "SELECT * FROM "+models.GameParticipant{}.TableName()+" WHERE game_id = $1 ORDER BY turn_order", gameId); err != nil {
		slog.Error("failed to get game participants", "error", err)
		return nil
	}
	return participants
}

func (r *PostgresGameRepository) AbandonGame(gameId int64) error {
	result, err := r.db.Exec("UPDATE "+models.Game{}.TableName()+" SET started = $1, active = $2 WHERE id = $3", false, false, gameId)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameId)
	}
	return nil
}

func (r *PostgresGameRepository) StartGame(gameId int64) error {
	result, err := r.db.Exec("UPDATE "+models.Game{}.TableName()+" SET started = $1, active = $2 WHERE id = $3", true, true, gameId)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameId)
	}
	return nil
}

func (r *PostgresGameRepository) EndGame(gameId int64) error {
	result, err := r.db.Exec("UPDATE "+models.Game{}.TableName()+" SET started = $1, active = $2 WHERE id = $3", true, false, gameId)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameId)
	}
	return nil
}
