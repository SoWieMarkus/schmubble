package game

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
)

// Repository is the persistence port for games, players and moves.
type Repository interface {
	CreateGame(ctx context.Context, arg sqlc.CreateGameParams) (sqlc.Game, error)
	GetGameByID(ctx context.Context, id int64) (sqlc.Game, error)
	GetGameForUpdate(ctx context.Context, id int64) (sqlc.Game, error)
	UpdateGameState(ctx context.Context, arg sqlc.UpdateGameStateParams) error
	ListGamesForUser(ctx context.Context, userID *int64) ([]sqlc.Game, error)

	CreateGamePlayer(ctx context.Context, arg sqlc.CreateGamePlayerParams) (sqlc.GamePlayer, error)
	ListGamePlayers(ctx context.Context, gameID int64) ([]sqlc.GamePlayer, error)
	GetGamePlayerByUser(ctx context.Context, arg sqlc.GetGamePlayerByUserParams) (sqlc.GamePlayer, error)
	UpdateGamePlayer(ctx context.Context, arg sqlc.UpdateGamePlayerParams) error
	SetGamePlayerReady(ctx context.Context, arg sqlc.SetGamePlayerReadyParams) error

	CreateMove(ctx context.Context, arg sqlc.CreateMoveParams) (sqlc.Move, error)
	ListMoves(ctx context.Context, gameID int64) ([]sqlc.Move, error)
}

type repo struct {
	q *sqlc.Queries
}

// NewRepository builds a Repository backed by the given sqlc.DBTX (pool or tx).
func NewRepository(db sqlc.DBTX) Repository {
	return &repo{q: sqlc.New(db)}
}

func (r *repo) CreateGame(ctx context.Context, arg sqlc.CreateGameParams) (sqlc.Game, error) {
	g, err := r.q.CreateGame(ctx, arg)
	return g, mapError(err)
}

func (r *repo) GetGameByID(ctx context.Context, id int64) (sqlc.Game, error) {
	g, err := r.q.GetGameByID(ctx, id)
	return g, mapError(err)
}

func (r *repo) GetGameForUpdate(ctx context.Context, id int64) (sqlc.Game, error) {
	g, err := r.q.GetGameForUpdate(ctx, id)
	return g, mapError(err)
}

func (r *repo) UpdateGameState(ctx context.Context, arg sqlc.UpdateGameStateParams) error {
	return mapError(r.q.UpdateGameState(ctx, arg))
}

func (r *repo) ListGamesForUser(ctx context.Context, userID *int64) ([]sqlc.Game, error) {
	g, err := r.q.ListGamesForUser(ctx, userID)
	return g, mapError(err)
}

func (r *repo) CreateGamePlayer(ctx context.Context, arg sqlc.CreateGamePlayerParams) (sqlc.GamePlayer, error) {
	p, err := r.q.CreateGamePlayer(ctx, arg)
	return p, mapError(err)
}

func (r *repo) ListGamePlayers(ctx context.Context, gameID int64) ([]sqlc.GamePlayer, error) {
	p, err := r.q.ListGamePlayers(ctx, gameID)
	return p, mapError(err)
}

func (r *repo) GetGamePlayerByUser(ctx context.Context, arg sqlc.GetGamePlayerByUserParams) (sqlc.GamePlayer, error) {
	p, err := r.q.GetGamePlayerByUser(ctx, arg)
	return p, mapError(err)
}

func (r *repo) UpdateGamePlayer(ctx context.Context, arg sqlc.UpdateGamePlayerParams) error {
	return mapError(r.q.UpdateGamePlayer(ctx, arg))
}

func (r *repo) SetGamePlayerReady(ctx context.Context, arg sqlc.SetGamePlayerReadyParams) error {
	return mapError(r.q.SetGamePlayerReady(ctx, arg))
}

func (r *repo) CreateMove(ctx context.Context, arg sqlc.CreateMoveParams) (sqlc.Move, error) {
	m, err := r.q.CreateMove(ctx, arg)
	return m, mapError(err)
}

func (r *repo) ListMoves(ctx context.Context, gameID int64) ([]sqlc.Move, error) {
	m, err := r.q.ListMoves(ctx, gameID)
	return m, mapError(err)
}

// mapError translates storage-level errors into domain sentinel errors.
func mapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrConflict
	}
	return err
}
