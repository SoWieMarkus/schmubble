package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
)

type PostgresRepository struct {
	db *db.Database
}

func NewPostgresRepository(db *db.Database) *PostgresRepository {
	if err := db.CreateTable(
		db.AddTable(models.Game{}),
		db.AddTable(models.Player{}),
		db.AddTable(models.Move{}),
		db.AddTable(models.Statistics{}),
	); err != nil {
		panic(err)
	}

	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(game models.Game, participants []models.Player) error {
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
	if err := transaction.Insert(&game); err != nil {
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

func (r *PostgresRepository) GetActiveGamesCountByCreatorId(userID int64) (int64, error) {
	tableName := models.Game{}.TableName()
	count, err := r.db.SelectInt("SELECT COUNT(*) FROM "+tableName+" WHERE creator_id = $1 AND active = $2", userID, true)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresRepository) GetGamePlayersByGameID(gameID int64) ([]models.Player, error) {
	var participants []models.Player
	_, err := r.db.Select(&participants, "SELECT * FROM "+models.Player{}.TableName()+" WHERE game_id = $1 ORDER BY turn_order", gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return participants, nil
	}
	if err != nil {
		return nil, err
	}
	return participants, nil
}

func (r *PostgresRepository) GetGamePlayerByGameIDAndPlayerID(gameID int64, playerID int64, isBot bool) (*models.Player, error) {
	var participant models.Player
	err := r.db.SelectOne(&participant, "SELECT * FROM "+models.Player{}.TableName()+" WHERE game_id = $1 AND player_id = $2 AND bot = $3", gameID, playerID, isBot)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &participant, nil
}

func (r *PostgresRepository) GetGameById(gameID int64) (*models.Game, error) {
	var game models.Game
	err := r.db.SelectOne(&game, "SELECT * FROM "+models.Game{}.TableName()+" WHERE id = $1", gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &game, nil
}

func (r *PostgresRepository) GetGameMovesByGameID(gameID int64) ([]models.Move, error) {
	var moves []models.Move
	_, err := r.db.Select(&moves, "SELECT * FROM "+models.Move{}.TableName()+" WHERE game_id = $1 ORDER BY created_at ASC", gameID)
	if errors.Is(err, sql.ErrNoRows) {
		return moves, nil
	}
	if err != nil {
		return nil, err
	}
	return moves, nil
}

func (r *PostgresRepository) Save(schmubble *schmubble.Schmubble) error {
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

	schmubbleGame, ok := schmubble.Game.(*models.Game)
	if !ok {
		return fmt.Errorf("schmubble game is not of type models.Game")
	}

	// Save game state
	count, err := transaction.Update(schmubbleGame)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("no game found with id %d", schmubbleGame.ID)
	}

	// Save players
	for _, player := range schmubble.Players {
		schmubblePlayer, ok := player.(*models.Player)
		if !ok {
			return fmt.Errorf("schmubble player is not of type models.Player")
		}
		if count, err := transaction.Update(schmubblePlayer); err != nil {
			return err
		} else if count == 0 {
			return fmt.Errorf("no player found with id %d, bot %v", schmubblePlayer.PlayerID, schmubblePlayer.Bot)
		}
	}
	// Insert new moves if any
	for _, move := range schmubble.Moves {
		schmubbleMove, ok := move.(*models.Move)
		if !ok {
			return fmt.Errorf("schmubble move is not of type models.Move")
		}

		if schmubbleMove.ID != 0 {
			continue // already saved
		}
		schmubbleMove.GameID = schmubbleGame.ID
		schmubbleMove.CreatedAt = time.Now()
		if err := transaction.Insert(schmubbleMove); err != nil {
			return err
		}
	}
	return transaction.Commit()
}

func (r *PostgresRepository) GetStatisticsByUserID(userID int64) (*models.Statistics, error) {
	var stats models.Statistics
	err := r.db.SelectOne(&stats, "SELECT * FROM "+models.Statistics{}.TableName()+" WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *PostgresRepository) GetGameInvitationsByUserID(userID int64) ([]models.Game, error) {
	var games []models.Game
	_, err := r.db.Select(&games, `
		SELECT g.* FROM `+models.Game{}.TableName()+` g
		JOIN `+models.Player{}.TableName()+` p ON g.id = p.game_id
		WHERE p.player_id = $1 AND p.invite_status = $2 AND p.bot = false
	`, userID, models.PlayerInvitePending)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return games, nil
}
