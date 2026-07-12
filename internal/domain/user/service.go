package user

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/auth"
	"github.com/SoWieMarkus/schmubble/internal/platform/database"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
)

const defaultElo = 1000

// TokenPair is the result of a successful authentication.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

// AuthResult bundles the authenticated user with a fresh token pair.
type AuthResult struct {
	User   User
	Tokens TokenPair
}

// Service implements the user/auth use cases.
type Service struct {
	pool   *pgxpool.Pool
	tokens *auth.TokenManager
}

func NewService(pool *pgxpool.Pool, tokens *auth.TokenManager) *Service {
	return &Service{pool: pool, tokens: tokens}
}

// repo returns a pool-scoped repository.
func (s *Service) repo() Repository {
	return NewRepository(s.pool)
}

// Register creates a user and its profile in a single transaction and returns a
// fresh token pair.
func (s *Service) Register(ctx context.Context, username, password string) (*AuthResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, domain.ErrInvalidInput
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	var createdUser User
	err = database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)
		u, err := r.CreateUser(ctx, username, passwordHash, "user")
		if err != nil {
			return err
		}
		if _, err := r.CreateProfile(ctx, u.ID, username, "", defaultElo); err != nil {
			return err
		}
		createdUser = u
		return nil
	})
	if err != nil {
		return nil, err
	}

	tokens, err := s.issueTokens(ctx, s.repo(), createdUser)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: createdUser, Tokens: *tokens}, nil
}

// Login verifies credentials and returns a fresh token pair.
func (s *Service) Login(ctx context.Context, username, password string) (*AuthResult, error) {
	r := s.repo()
	u, err := r.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		return nil, domain.ErrUnauthorized
	}

	tokens, err := s.issueTokens(ctx, r, u)
	if err != nil {
		return nil, err
	}
	return &AuthResult{User: u, Tokens: *tokens}, nil
}

// Refresh rotates a refresh token: it verifies the presented token, revokes it
// and issues a new pair. Reusing a revoked/expired token is rejected.
func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (*AuthResult, error) {
	tokenHash := auth.HashRefreshToken(rawRefreshToken)

	var result *AuthResult
	err := database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)
		stored, err := r.GetRefreshTokenByHash(ctx, tokenHash)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrUnauthorized
			}
			return err
		}
		if stored.RevokedAt != nil || time.Now().After(stored.ExpiresAt) {
			return domain.ErrUnauthorized
		}
		if err := r.RevokeRefreshToken(ctx, stored.ID); err != nil {
			return err
		}

		u, err := r.GetUserByID(ctx, stored.UserID)
		if err != nil {
			return err
		}
		tokens, err := s.issueTokens(ctx, r, u)
		if err != nil {
			return err
		}
		result = &AuthResult{User: u, Tokens: *tokens}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Logout revokes the presented refresh token. Unknown tokens are treated as a
// no-op so logout is idempotent and does not leak token existence.
func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	tokenHash := auth.HashRefreshToken(rawRefreshToken)
	r := s.repo()
	stored, err := r.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	return r.RevokeRefreshToken(ctx, stored.ID)
}

// GetProfile returns the profile for a user.
func (s *Service) GetProfile(ctx context.Context, userID int64) (Profile, error) {
	return s.repo().GetProfileByUserID(ctx, userID)
}

// UpdateProfile updates the mutable fields of a user's profile.
func (s *Service) UpdateProfile(ctx context.Context, userID int64, displayName, avatar string) (Profile, error) {
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		return Profile{}, domain.ErrInvalidInput
	}
	return s.repo().UpdateProfile(ctx, userID, displayName, avatar)
}

// issueTokens creates an access token and a persisted refresh token for a user.
func (s *Service) issueTokens(ctx context.Context, r Repository, u User) (*TokenPair, error) {
	accessToken, err := s.tokens.GenerateAccessToken(u.ID, u.Role)
	if err != nil {
		return nil, err
	}

	rawRefresh, refreshHash, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(s.tokens.RefreshTokenTTL())
	if _, err := r.CreateRefreshToken(ctx, u.ID, refreshHash, expiresAt); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    s.tokens.AccessTokenTTL(),
	}, nil
}

// compile-time assurance that pool-scoped queries satisfy DBTX.
var _ sqlc.DBTX = (*pgxpool.Pool)(nil)
