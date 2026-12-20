package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
)

// User is an account as the auth package sees it.
type User struct {
	ID           int64
	Username     string
	DisplayName  string
	Avatar       string
	Skin         string
	Locale       string
	PasswordHash string
	XP           int
	CreatedAt    time.Time
}

// Session is a stored login. The token itself is never stored.
type Session struct {
	ID         int64
	UserID     int64
	UserAgent  string
	IP         string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
}

// NewUser describes an account to create.
type NewUser struct {
	Username     string
	DisplayName  string
	PasswordHash string
	Locale       string
}

// NewSession describes a session to create.
type NewSession struct {
	TokenHash []byte
	UserID    int64
	UserAgent string
	IP        string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// errUserNotFound is returned by lookups for users that do not exist. The
// service turns it into a generic credentials error.
var errUserNotFound = errors.New("user not found")

// Repository is the persistence the auth service needs.
type Repository interface {
	CreateUser(ctx context.Context, u NewUser) (User, error)
	UserByUsername(ctx context.Context, username string) (User, error)
	UserByID(ctx context.Context, id int64) (User, error)
	ChangePassword(ctx context.Context, userID int64, passwordHash string, keepSessionID int64) error
	DeleteUser(ctx context.Context, id int64) error

	UserBySSO(ctx context.Context, issuer, subject string) (User, error)
	CreateSSOUser(ctx context.Context, u NewUser, issuer, subject string) (User, error)
	LinkSSO(ctx context.Context, userID int64, issuer, subject string) error
	UnlinkSSO(ctx context.Context, userID int64) error
	HasSSO(ctx context.Context, userID int64) (bool, error)

	CreateSession(ctx context.Context, s NewSession) (Session, error)
	SessionByTokenHash(ctx context.Context, hash []byte, now time.Time) (Session, User, error)
	TouchSession(ctx context.Context, id int64, now, expiresAt time.Time) error
	ListSessions(ctx context.Context, userID int64, now time.Time) ([]Session, error)
	DeleteSessionByTokenHash(ctx context.Context, hash []byte) error
	DeleteSession(ctx context.Context, userID, id int64) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error)
}

// SQLRepository implements Repository on top of the sqlc queries.
type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) CreateUser(ctx context.Context, u NewUser) (User, error) {
	row, err := r.st.CreateUser(ctx, store.CreateUserParams{
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		PasswordHash: u.PasswordHash,
		Locale:       u.Locale,
	})
	if store.IsUniqueViolation(err) {
		return User{}, ErrUsernameTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return toUser(row), nil
}

func (r *SQLRepository) UserByUsername(ctx context.Context, username string) (User, error) {
	u, err := r.st.GetUserByUsername(ctx, username)
	if store.IsNotFound(err) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return toUser(u), nil
}

func (r *SQLRepository) UserByID(ctx context.Context, id int64) (User, error) {
	u, err := r.st.GetUser(ctx, id)
	if store.IsNotFound(err) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return toUser(u), nil
}

// ChangePassword stores the new hash and logs out every other session of the
// user in one transaction.
func (r *SQLRepository) ChangePassword(ctx context.Context, userID int64, passwordHash string, keepSessionID int64) error {
	return r.st.InTx(ctx, func(q *store.Queries) error {
		if err := q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{ID: userID, PasswordHash: passwordHash}); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := q.DeleteOtherSessions(ctx, store.DeleteOtherSessionsParams{UserID: userID, KeepID: keepSessionID}); err != nil {
			return fmt.Errorf("delete other sessions: %w", err)
		}
		return nil
	})
}

func (r *SQLRepository) DeleteUser(ctx context.Context, id int64) error {
	if err := r.st.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}

func (r *SQLRepository) CreateSession(ctx context.Context, s NewSession) (Session, error) {
	row, err := r.st.CreateSession(ctx, store.CreateSessionParams{
		TokenHash: s.TokenHash,
		UserID:    s.UserID,
		UserAgent: s.UserAgent,
		Ip:        s.IP,
		Now:       s.CreatedAt,
		ExpiresAt: s.ExpiresAt,
	})
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return toSession(row), nil
}

func (r *SQLRepository) SessionByTokenHash(ctx context.Context, hash []byte, now time.Time) (Session, User, error) {
	row, err := r.st.GetSessionWithUser(ctx, store.GetSessionWithUserParams{TokenHash: hash, Now: now})
	if store.IsNotFound(err) {
		return Session{}, User{}, ErrUnauthenticated
	}
	if err != nil {
		return Session{}, User{}, fmt.Errorf("get session: %w", err)
	}
	return toSession(row.Session), toUser(row.User), nil
}

func (r *SQLRepository) TouchSession(ctx context.Context, id int64, now, expiresAt time.Time) error {
	if err := r.st.TouchSession(ctx, store.TouchSessionParams{ID: id, Now: now, ExpiresAt: expiresAt}); err != nil {
		return fmt.Errorf("touch session: %w", err)
	}
	return nil
}

func (r *SQLRepository) ListSessions(ctx context.Context, userID int64, now time.Time) ([]Session, error) {
	rows, err := r.st.ListSessions(ctx, store.ListSessionsParams{UserID: userID, Now: now})
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	sessions := make([]Session, len(rows))
	for i, row := range rows {
		sessions[i] = toSession(row)
	}
	return sessions, nil
}

func (r *SQLRepository) DeleteSessionByTokenHash(ctx context.Context, hash []byte) error {
	if err := r.st.DeleteSessionByHash(ctx, hash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (r *SQLRepository) DeleteSession(ctx context.Context, userID, id int64) error {
	n, err := r.st.DeleteSession(ctx, store.DeleteSessionParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if n == 0 {
		return ErrSessionNotFound
	}
	return nil
}

func (r *SQLRepository) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	n, err := r.st.DeleteExpiredSessions(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return n, nil
}

func toUser(u store.User) User {
	return User{
		ID:           u.ID,
		Username:     u.Username,
		DisplayName:  u.DisplayName,
		Avatar:       u.Avatar,
		Skin:         u.Skin,
		Locale:       u.Locale,
		PasswordHash: u.PasswordHash,
		XP:           int(u.Xp),
		CreatedAt:    u.CreatedAt,
	}
}

func toSession(s store.Session) Session {
	return Session{
		ID:         s.ID,
		UserID:     s.UserID,
		UserAgent:  s.UserAgent,
		IP:         s.Ip,
		CreatedAt:  s.CreatedAt,
		LastSeenAt: s.LastSeenAt,
		ExpiresAt:  s.ExpiresAt,
	}
}
