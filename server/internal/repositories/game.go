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
	CreateGame(game *models.Game, participants []*models.GameParticipant) error
	GetActiveGamesCountByCreatorId(creatorId int64) int64
	GetParticipantsOfGame(gameID int64) []models.GameParticipant
	AbandonGame(gameID int64) error
	StartGame(gameID int64) error
	EndGame(gameID int64) error
	GetGameById(gameID int64) *models.Game
	GameExists(gameID int64) bool
	AnswerGameInvitation(gameID int64, userID int64, accept bool) error
	GetGameInvitations(userID int64) []models.GameWithCreator
}

type PostgresGameRepository struct {
	db *db.Database
}

func NewPostgresGameRepository(db *db.Database) *PostgresGameRepository {
	if err := db.CreateTable(
		db.AddTable(models.Game{}),
		db.AddTable(models.GameParticipant{}),
		db.AddTable(models.GameMove{}),
		db.AddTable(models.UserProfile{}),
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

func (r *PostgresGameRepository) GetParticipantsOfGame(gameID int64) []models.GameParticipant {
	var participants []models.GameParticipant
	if _, err := r.db.Select(&participants, "SELECT * FROM "+models.GameParticipant{}.TableName()+" WHERE game_id = $1 ORDER BY turn_order", gameID); err != nil {
		slog.Error("failed to get game participants", "error", err)
		return nil
	}
	return participants
}

func (r *PostgresGameRepository) AbandonGame(gameID int64) error {
	result, err := r.db.Exec("UPDATE "+models.Game{}.TableName()+" SET started = $1, active = $2 WHERE id = $3", false, false, gameID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameID)
	}
	return nil
}

func (r *PostgresGameRepository) StartGame(gameID int64) error {
	result, err := r.db.Exec("UPDATE "+models.Game{}.TableName()+" SET started = $1, active = $2 WHERE id = $3", true, true, gameID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameID)
	}
	return nil
}

func (r *PostgresGameRepository) EndGame(gameID int64) error {
	result, err := r.db.Exec("UPDATE "+models.Game{}.TableName()+" SET started = $1, active = $2 WHERE id = $3", true, false, gameID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameID)
	}
	return nil
}

func (r *PostgresGameRepository) AnswerGameInvitation(gameID int64, userID int64, accept bool) error {
	answer := models.GameParticipantInviteDeclined
	if accept {
		answer = models.GameParticipantInviteAccepted
	}

	result, err := r.db.Exec("UPDATE "+models.GameParticipant{}.TableName()+" SET invite_status = $1 WHERE game_id = $2 AND participant_id = $3 AND is_bot = $4 AND invite_status = $5",
		answer, gameID, userID, false, models.GameParticipantInvitePending)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no game found with id %d", gameID)
	}
	return nil
}

func (r *PostgresGameRepository) GetGameById(gameID int64) *models.Game {
	var game models.Game
	if err := r.db.SelectOne(&game, "SELECT * FROM "+models.Game{}.TableName()+" WHERE id = $1", gameID); err != nil {
		slog.Error("failed to get game by id", "error", err)
		return nil
	}
	return &game
}

func (r *PostgresGameRepository) GameExists(gameID int64) bool {
	var count int
	tableName := models.Game{}.TableName()
	if err := r.db.SelectOne(&count, "SELECT COUNT(*) FROM "+tableName+" WHERE id = $1", gameID); err != nil {
		slog.Error("failed to check if game with id exists", "error", err)
		return false
	}
	return count > 0
}

func (r *PostgresGameRepository) GetGameInvitations(userID int64) []models.GameWithCreator {
	var games []models.GameWithCreator
	query := fmt.Sprintf(
		`SELECT
			g.*,
			u.display_name AS creator_display_name,
			u.avatar AS creator_avatar,
			u.elo AS creator_elo,
			u.online AS creator_online
		FROM %s g
		JOIN %s gp ON g.id = gp.game_id
		JOIN %s u ON g.creator_id = u.user_id
		WHERE gp.participant_id = $1 AND gp.is_bot = $2 AND gp.invite_status = $3`,
		models.Game{}.TableName(), models.GameParticipant{}.TableName(), models.UserProfile{}.TableName(),
	)
	if _, err := r.db.Select(&games, query, userID, false, models.GameParticipantInvitePending); err != nil {
		slog.Error("failed to check if game invitation exists", "error", err)
		return nil
	}
	return games
}
