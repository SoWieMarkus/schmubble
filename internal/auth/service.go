// Package auth handles accounts, password login and server side sessions.
//
// A session is an opaque random token in an HttpOnly cookie. The database
// only stores its SHA-256 hash, so a leaked database does not leak usable
// sessions. Sessions slide: every use within the TTL extends them.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
)

// touchInterval limits how often a session's last_seen_at is written, so a
// burst of requests does not turn into a burst of writes.
const touchInterval = 5 * time.Minute

// DefaultLocale is used when a client does not send one at registration.
const DefaultLocale = "en"

// Config tunes sign-up and sessions.
type Config struct {
	// PasswordRegistrationEnabled allows accounts that do not come from the
	// login provider.
	PasswordRegistrationEnabled bool
	// PasswordLoginEnabled allows logging in without the login provider.
	PasswordLoginEnabled bool
	SessionTTL           time.Duration
}

// Identity is the authenticated caller of a request.
type Identity struct {
	UserID      int64
	Username    string
	DisplayName string
	Avatar      string
	Skin        string
	Locale      string
	// Total experience points, as of the start of the request.
	XP        int
	CreatedAt time.Time
	SessionID int64
	// LoggedInAt is when the session started.
	LoggedInAt time.Time
}

// ClientInfo describes the device a session belongs to.
type ClientInfo struct {
	UserAgent string
	IP        string
}

// Issued is a freshly created session. Token is only ever handed to the
// client.
type Issued struct {
	Token     string
	ExpiresAt time.Time
	Identity  Identity
}

// Registration is the input of Register.
type Registration struct {
	Username    string
	Password    string
	DisplayName string
	Locale      string
}

// Service handles registration, login, sessions and account changes.
type Service struct {
	repo    Repository
	metrics *metrics.Metrics
	cfg     Config
	now     func() time.Time
	// appLogins wait for the mobile app to pick up its session.
	appLogins appLogins
	// beforeDelete runs before an account is deleted, see SetBeforeDelete.
	beforeDelete func(ctx context.Context, userID int64) error
}

func NewService(repo Repository, m *metrics.Metrics, cfg Config) *Service {
	return &Service{repo: repo, metrics: m, cfg: cfg, now: func() time.Time { return time.Now().UTC() }}
}

// SetBeforeDelete registers cleanup that must run before an account is
// deleted, like leaving running games.
func (s *Service) SetBeforeDelete(fn func(ctx context.Context, userID int64) error) {
	s.beforeDelete = fn
}

// PasswordRegistrationEnabled reports whether new accounts can be created with
// a username and password instead of the login provider.
func (s *Service) PasswordRegistrationEnabled() bool {
	return s.cfg.PasswordRegistrationEnabled
}

// PasswordLoginEnabled reports whether users can log in with a username and
// password instead of the login provider.
func (s *Service) PasswordLoginEnabled() bool {
	return s.cfg.PasswordLoginEnabled
}

// Register creates an account and logs it in, unless new accounts need the
// login provider.
func (s *Service) Register(ctx context.Context, reg Registration, client ClientInfo) (Issued, error) {
	if !s.cfg.PasswordRegistrationEnabled {
		return Issued{}, ErrPasswordRegistrationClosed
	}
	username := strings.TrimSpace(reg.Username)
	displayName := strings.TrimSpace(reg.DisplayName)
	if displayName == "" {
		displayName = username
	}
	locale := reg.Locale
	if locale == "" {
		locale = DefaultLocale
	}
	hash, err := hashPassword(reg.Password)
	if err != nil {
		return Issued{}, err
	}
	user, err := s.repo.CreateUser(ctx, NewUser{
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: hash,
		Locale:       locale,
	})
	if err != nil {
		return Issued{}, err
	}
	s.metrics.Login("registered")
	return s.issue(ctx, user, client)
}

// Login checks the credentials and issues a new session, unless logging in
// needs the login provider.
func (s *Service) Login(ctx context.Context, username, password string, client ClientInfo) (Issued, error) {
	if !s.cfg.PasswordLoginEnabled {
		return Issued{}, ErrPasswordLoginClosed
	}
	user, err := s.repo.UserByUsername(ctx, strings.TrimSpace(username))
	if errors.Is(err, errUserNotFound) {
		// Spend the same time as a real check so timing does not reveal
		// which usernames exist.
		_, _ = verifyPassword(password, dummyHash)
		s.metrics.Login("failure")
		return Issued{}, ErrInvalidCredentials
	}
	if err != nil {
		return Issued{}, err
	}
	if user.PasswordHash == "" {
		// Only logs in through the provider. Do not reveal that either.
		_, _ = verifyPassword(password, dummyHash)
		s.metrics.Login("failure")
		return Issued{}, ErrInvalidCredentials
	}
	ok, err := verifyPassword(password, user.PasswordHash)
	if err != nil {
		return Issued{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		s.metrics.Login("failure")
		return Issued{}, ErrInvalidCredentials
	}
	s.metrics.Login("success")
	return s.issue(ctx, user, client)
}

func (s *Service) issue(ctx context.Context, user User, client ClientInfo) (Issued, error) {
	token := rand.Text()
	now := s.now()
	expires := now.Add(s.cfg.SessionTTL)
	session, err := s.repo.CreateSession(ctx, NewSession{
		TokenHash: hashToken(token),
		UserID:    user.ID,
		UserAgent: truncate(client.UserAgent, 255),
		IP:        truncate(client.IP, 64),
		CreatedAt: now,
		ExpiresAt: expires,
	})
	if err != nil {
		return Issued{}, err
	}
	return Issued{Token: token, ExpiresAt: expires, Identity: identityOf(user, session)}, nil
}

// Authenticate resolves a session token to its user and slides the expiry.
// The returned time is the new expiry when the session was extended, zero
// otherwise.
func (s *Service) Authenticate(ctx context.Context, token string) (Identity, time.Time, error) {
	if token == "" {
		return Identity{}, time.Time{}, ErrUnauthenticated
	}
	now := s.now()
	session, user, err := s.repo.SessionByTokenHash(ctx, hashToken(token), now)
	if err != nil {
		return Identity{}, time.Time{}, err
	}
	identity := identityOf(user, session)
	if now.Sub(session.LastSeenAt) < touchInterval {
		return identity, time.Time{}, nil
	}
	expires := now.Add(s.cfg.SessionTTL)
	if err := s.repo.TouchSession(ctx, session.ID, now, expires); err != nil {
		return Identity{}, time.Time{}, err
	}
	return identity, expires, nil
}

// Logout ends the session of token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSessionByTokenHash(ctx, hashToken(token))
}

// ChangePassword replaces the password and ends all other sessions. Accounts
// without a password get their first one.
func (s *Service) ChangePassword(ctx context.Context, id Identity, current, next string) error {
	if err := s.confirm(ctx, id, current); err != nil {
		return err
	}
	hash, err := hashPassword(next)
	if err != nil {
		return err
	}
	return s.repo.ChangePassword(ctx, id.UserID, hash, id.SessionID)
}

// Sessions lists the active sessions of a user.
func (s *Service) Sessions(ctx context.Context, userID int64) ([]Session, error) {
	return s.repo.ListSessions(ctx, userID, s.now())
}

// RevokeSession ends one session of the user.
func (s *Service) RevokeSession(ctx context.Context, userID, sessionID int64) error {
	return s.repo.DeleteSession(ctx, userID, sessionID)
}

// DeleteAccount removes the user and everything they own after confirming
// that it is really them.
func (s *Service) DeleteAccount(ctx context.Context, id Identity, password string) error {
	if err := s.confirm(ctx, id, password); err != nil {
		return err
	}
	if s.beforeDelete != nil {
		if err := s.beforeDelete(ctx, id.UserID); err != nil {
			return err
		}
	}
	return s.repo.DeleteUser(ctx, id.UserID)
}

// PurgeExpiredSessions removes sessions that can no longer be used.
func (s *Service) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	return s.repo.DeleteExpiredSessions(ctx, s.now())
}

// confirm checks the password before a sensitive change. Accounts without one
// need a fresh login instead.
func (s *Service) confirm(ctx context.Context, id Identity, password string) error {
	user, err := s.repo.UserByID(ctx, id.UserID)
	if errors.Is(err, errUserNotFound) {
		return ErrUnauthenticated
	}
	if err != nil {
		return err
	}
	if user.PasswordHash == "" {
		if s.now().Sub(id.LoggedInAt) > reauthWindow {
			return ErrReauthRequired
		}
		return nil
	}
	ok, err := verifyPassword(password, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return ErrWrongPassword
	}
	return nil
}

func identityOf(u User, session Session) Identity {
	return Identity{
		UserID:      u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Avatar:      u.Avatar,
		Skin:        u.Skin,
		Locale:      u.Locale,
		XP:          u.XP,
		CreatedAt:   u.CreatedAt,
		SessionID:   session.ID,
		LoggedInAt:  session.CreatedAt,
	}
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
