package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
)

// RefreshToken is the domain representation of a stored refresh token.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    int64
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// Repository is the persistence port for users, profiles and refresh tokens.
// Implementations translate storage errors into domain errors.
type Repository interface {
	CreateUser(ctx context.Context, username, passwordHash, role string) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
	GetUserByUsername(ctx context.Context, username string) (User, error)

	CreateProfile(ctx context.Context, userID int64, displayName, avatar string, elo int32) (Profile, error)
	GetProfileByUserID(ctx context.Context, userID int64) (Profile, error)
	UpdateProfile(ctx context.Context, userID int64, displayName, avatar string) (Profile, error)

	CreateRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) (RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id uuid.UUID) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID int64) error
}

// repo is a sqlc-backed Repository. It is created over any sqlc.DBTX, so it can
// operate on the pool or inside a transaction.
type repo struct {
	q *sqlc.Queries
}

// NewRepository builds a Repository backed by the given sqlc.DBTX (pool or tx).
func NewRepository(db sqlc.DBTX) Repository {
	return &repo{q: sqlc.New(db)}
}

func (r *repo) CreateUser(ctx context.Context, username, passwordHash, role string) (User, error) {
	u, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		Username:     username,
		PasswordHash: passwordHash,
		Role:         role,
	})
	if err != nil {
		return User{}, mapError(err)
	}
	return toUser(u), nil
}

func (r *repo) GetUserByID(ctx context.Context, id int64) (User, error) {
	u, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return User{}, mapError(err)
	}
	return toUser(u), nil
}

func (r *repo) GetUserByUsername(ctx context.Context, username string) (User, error) {
	u, err := r.q.GetUserByUsername(ctx, username)
	if err != nil {
		return User{}, mapError(err)
	}
	return toUser(u), nil
}

func (r *repo) CreateProfile(ctx context.Context, userID int64, displayName, avatar string, elo int32) (Profile, error) {
	p, err := r.q.CreateProfile(ctx, sqlc.CreateProfileParams{
		UserID:      userID,
		DisplayName: displayName,
		Avatar:      avatar,
		Elo:         elo,
	})
	if err != nil {
		return Profile{}, mapError(err)
	}
	return toProfile(p), nil
}

func (r *repo) GetProfileByUserID(ctx context.Context, userID int64) (Profile, error) {
	p, err := r.q.GetProfileByUserID(ctx, userID)
	if err != nil {
		return Profile{}, mapError(err)
	}
	return toProfile(p), nil
}

func (r *repo) UpdateProfile(ctx context.Context, userID int64, displayName, avatar string) (Profile, error) {
	p, err := r.q.UpdateProfile(ctx, sqlc.UpdateProfileParams{
		UserID:      userID,
		DisplayName: displayName,
		Avatar:      avatar,
	})
	if err != nil {
		return Profile{}, mapError(err)
	}
	return toProfile(p), nil
}

func (r *repo) CreateRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) (RefreshToken, error) {
	t, err := r.q.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return RefreshToken{}, mapError(err)
	}
	return toRefreshToken(t), nil
}

func (r *repo) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshToken, error) {
	t, err := r.q.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return RefreshToken{}, mapError(err)
	}
	return toRefreshToken(t), nil
}

func (r *repo) RevokeRefreshToken(ctx context.Context, id uuid.UUID) error {
	return mapError(r.q.RevokeRefreshToken(ctx, id))
}

func (r *repo) RevokeAllUserRefreshTokens(ctx context.Context, userID int64) error {
	return mapError(r.q.RevokeAllUserRefreshTokens(ctx, userID))
}

func toUser(u sqlc.User) User {
	return User{
		ID:           u.ID,
		Username:     u.Username,
		PasswordHash: u.PasswordHash,
		Role:         u.Role,
		CreatedAt:    u.CreatedAt,
	}
}

func toProfile(p sqlc.UserProfile) Profile {
	return Profile{
		UserID:      p.UserID,
		DisplayName: p.DisplayName,
		Avatar:      p.Avatar,
		Elo:         p.Elo,
		CreatedAt:   p.CreatedAt,
	}
}

func toRefreshToken(t sqlc.RefreshToken) RefreshToken {
	rt := RefreshToken{
		ID:        t.ID,
		UserID:    t.UserID,
		ExpiresAt: t.ExpiresAt,
	}
	if t.RevokedAt.Valid {
		revoked := t.RevokedAt.Time
		rt.RevokedAt = &revoked
	}
	return rt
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
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return domain.ErrConflict
	}
	return err
}
