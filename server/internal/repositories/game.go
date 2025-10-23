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
	GetRunningGamesOfUser(userID int64) []models.GameWithParticipantProfiles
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
		db.AddTable(models.Bot{}),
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

func (r *PostgresGameRepository) GetRunningGamesOfUser(userID int64) []models.GameWithParticipantProfiles {
	query := `
    SELECT
        g.id AS "id",
        g.active AS "active",
        g.started AS "started",
        g.creator_id AS "creator_id",
        g.created_at AS "created_at",
        g.language AS "language",
        g.board AS "board",
        g.turn AS "turn",
        g.current_participant AS "current_participant",
        gp.game_id AS "game_id",
        gp.participant_id AS "participant_id",
        gp.is_bot AS "is_bot",
        gp.score AS "score",
        gp.invite_status AS "invite_status",
        gp.forfeited AS "forfeited",
        gp.turn_order AS "turn_order",
        -- User details
        CASE
            WHEN gp.is_bot = false THEN u.display_name
            ELSE b.name
        END AS "participant_display_name",
        CASE
            WHEN gp.is_bot = false THEN u.avatar
            ELSE b.avatar
        END AS "participant_avatar",
        CASE
            WHEN gp.is_bot = false THEN u.online
            ELSE true
        END AS "participant_online"
    FROM
        game_participants gp
    JOIN
        games g ON gp.game_id = g.id
    LEFT JOIN
        user_profiles u ON gp.participant_id = u.user_id AND gp.is_bot = false
    LEFT JOIN
        bots b ON gp.participant_id = b.id AND gp.is_bot = true
    WHERE
        g.id IN (
            SELECT game_id
            FROM game_participants
            WHERE participant_id = $1
			AND is_bot = false
        ) AND g.active = true AND g.started = true
    ORDER BY g.id ASC, gp.turn_order ASC;
`

	var rows []struct {
		models.Game
		models.GameParticipantProfile
	}
	_, err := r.db.Select(&rows, query, userID)
	if err != nil {
		slog.Error("failed to get running games of user", "error", err)
		return []models.GameWithParticipantProfiles{}
	}

	// Group participants by game
	gamesMap := make(map[int64]*models.GameWithParticipantProfiles)
	for _, row := range rows {
		// Check if the game already exists in the map
		if _, exists := gamesMap[row.ID]; !exists {
			gamesMap[row.ID] = &models.GameWithParticipantProfiles{
				Game:         row.Game,
				Participants: []models.GameParticipantProfile{},
			}
		}

		gamesMap[row.ID].Participants = append(
			gamesMap[row.ID].Participants,
			row.GameParticipantProfile,
		)
	}

	games := make([]models.GameWithParticipantProfiles, 0, len(gamesMap))
	for _, game := range gamesMap {
		games = append(games, *game)
	}

	return games
}
