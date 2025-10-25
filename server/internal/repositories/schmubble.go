package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	schmubble "github.com/SoWieMarkus/schmubble/server/internal/games"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type SchmubbleRepository interface {
	Create(game *models.SchmubbleGame, participants []models.SchmubbleParticipant) error
	Save(schmubble *schmubble.Schmubble) error
	Load(gameID int64) *schmubble.Schmubble
	GetActiveGamesCountByCreatorId(creatorId int64) (int64, error)
	GetGameParticipantsByGameID(gameID int64) ([]*models.SchmubbleParticipant, error)
	GetGameById(gameID int64) (*models.SchmubbleGame, error)
	GetGameMovesByGameID(gameID int64) ([]*models.SchmubbleMove, error)
	GetStatisticsByUserID(userID int64) (*models.SchmubbleStatistics, error)
	GetGameInvitationsByUserID(userID int64) ([]models.SchmubbleGame, error)
}

type PostgresSchmubbleRepository struct {
	db *db.Database
}

func NewPostgresSchmubbleRepository(db *db.Database) *PostgresSchmubbleRepository {
	if err := db.CreateTable(
		db.AddTable(models.SchmubbleGame{}),
		db.AddTable(models.SchmubbleParticipant{}),
		db.AddTable(models.SchmubbleMove{}),
		db.AddTable(models.SchmubbleStatistics{}),
		db.AddTable(models.UserProfile{}),
		db.AddTable(models.Bot{}),
	); err != nil {
		panic(err)
	}

	return &PostgresSchmubbleRepository{db: db}
}

func (r *PostgresSchmubbleRepository) Create(game *models.SchmubbleGame, participants []models.SchmubbleParticipant) error {
	// Nil checks to avoid panic of db.Insert()
	if game == nil {
		return fmt.Errorf("passed nil pointer as game")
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
		if err := transaction.Insert(&participant); err != nil {
			return err
		}
	}
	return transaction.Commit()
}

func (r *PostgresSchmubbleRepository) GetActiveGamesCountByCreatorId(userID int64) (int64, error) {
	tableName := models.SchmubbleGame{}.TableName()
	count, err := r.db.SelectInt("SELECT COUNT(*) FROM "+tableName+" WHERE creator_id = $1 AND active = $2", userID, true)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresSchmubbleRepository) GetGameParticipantsByGameID(gameID int64) ([]*models.SchmubbleParticipant, error) {
	var participants []*models.SchmubbleParticipant
	_, err := r.db.Select(&participants, "SELECT * FROM "+models.SchmubbleParticipant{}.TableName()+" WHERE game_id = $1 ORDER BY turn_order", gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return participants, nil
	}
	if err != nil {
		return nil, err
	}
	return participants, nil
}

func (r *PostgresSchmubbleRepository) GetGameById(gameID int64) (*models.SchmubbleGame, error) {
	var game models.SchmubbleGame
	err := r.db.SelectOne(&game, "SELECT * FROM "+models.SchmubbleGame{}.TableName()+" WHERE id = $1", gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &game, nil
}

func (r *PostgresSchmubbleRepository) GetGameMovesByGameID(gameID int64) ([]*models.SchmubbleMove, error) {
	var moves []*models.SchmubbleMove
	_, err := r.db.Select(&moves, "SELECT * FROM "+models.SchmubbleMove{}.TableName()+" WHERE game_id = $1 ORDER BY created_at ASC", gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return moves, nil
	}
	if err != nil {
		return nil, err
	}
	return moves, nil
}

func (r *PostgresSchmubbleRepository) Save(schmubble *schmubble.Schmubble) error {
	if schmubble == nil {
		return fmt.Errorf("passed nil pointer as schmubble game")
	}
	if schmubble.Game == nil {
		return fmt.Errorf("passed nil pointer as schmubble game.Game")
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

	// Save game state
	count, err := transaction.Update(schmubble.Game)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("no game found with id %d", schmubble.Game.ID)
	}

	// Save participants
	for _, participant := range schmubble.Participants {
		if count, err := transaction.Update(participant); err != nil {
			return err
		} else if count == 0 {
			return fmt.Errorf("no participant found with id %d", participant.ParticipantID)
		}
	}
	// Insert new moves if any
	for _, move := range schmubble.Moves {
		if move.ID != 0 {
			continue // already saved
		}
		move.GameID = schmubble.Game.ID
		move.CreatedAt = time.Now()
		if err := transaction.Insert(move); err != nil {
			return err
		}
	}
	return transaction.Commit()
}

func (r *PostgresSchmubbleRepository) Load(gameID int64) *schmubble.Schmubble {
	game, err := r.GetGameById(gameID)
	if err != nil || game == nil {
		return nil
	}

	participants, err := r.GetGameParticipantsByGameID(gameID)
	if err != nil || participants == nil {
		return nil
	}

	moves, err := r.GetGameMovesByGameID(gameID)
	if err != nil || moves == nil {
		return nil
	}

	schmubbleGame := schmubble.NewSchmubbleGame(game, participants, moves)
	return schmubbleGame
}

func (r *PostgresSchmubbleRepository) GetStatisticsByUserID(userID int64) (*models.SchmubbleStatistics, error) {
	var stats models.SchmubbleStatistics
	err := r.db.SelectOne(&stats, "SELECT * FROM "+models.SchmubbleStatistics{}.TableName()+" WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *PostgresSchmubbleRepository) GetGameInvitationsByUserID(userID int64) ([]models.SchmubbleGame, error) {
	var games []models.SchmubbleGame
	_, err := r.db.Select(&games, `
		SELECT g.* FROM `+models.SchmubbleGame{}.TableName()+` g
		JOIN `+models.SchmubbleParticipant{}.TableName()+` p ON g.id = p.game_id
		WHERE p.participant_id = $1 AND p.invite_status = $2 AND p.is_bot = false
	`, userID, models.SchmubbleParticipantInvitePending)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return games, nil
}
