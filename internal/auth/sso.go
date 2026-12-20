package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"time"
)

// reauthWindow is how fresh a login must be for sensitive changes to an
// account that has no password to confirm them with.
const reauthWindow = 10 * time.Minute

// ExternalIdentity is a user as the login provider knows them. Issuer and
// Subject identify them, Username is only a suggestion for new accounts.
type ExternalIdentity struct {
	Issuer   string
	Subject  string
	Username string
	// Locale is the UI language of a new account, DefaultLocale when empty.
	Locale string
}

// SignInMethods tells how a user can log in.
type SignInMethods struct {
	Password bool
	SSO      bool
}

// LoginSSO issues a session for a user the login provider has verified.
// Unknown users get a new account, the provider decides who may log in.
//
// An existing account with the same username is never taken over: the names of
// both systems are independent. Its owner links it with LinkSSO.
func (s *Service) LoginSSO(ctx context.Context, ext ExternalIdentity, client ClientInfo) (Issued, error) {
	user, err := s.repo.UserBySSO(ctx, ext.Issuer, ext.Subject)
	if err == nil {
		s.metrics.Login("success")
		return s.issue(ctx, user, client)
	}
	if !errors.Is(err, errUserNotFound) {
		return Issued{}, err
	}
	user, err = s.repo.CreateSSOUser(ctx, newSSOUser(ext), ext.Issuer, ext.Subject)
	if errors.Is(err, ErrUsernameTaken) {
		return Issued{}, ErrSSOUsernameTaken
	}
	if err != nil {
		return Issued{}, err
	}
	s.metrics.Login("registered")
	return s.issue(ctx, user, client)
}

// LinkSSO lets the user log in through the provider from now on.
func (s *Service) LinkSSO(ctx context.Context, userID int64, ext ExternalIdentity) error {
	return s.repo.LinkSSO(ctx, userID, ext.Issuer, ext.Subject)
}

// UnlinkSSO removes the login through the provider, unless it is the only way
// into the account.
func (s *Service) UnlinkSSO(ctx context.Context, userID int64) error {
	if !s.cfg.PasswordLoginEnabled {
		return ErrPasswordLoginClosed
	}
	methods, err := s.SignInMethods(ctx, userID)
	if err != nil {
		return err
	}
	if !methods.Password {
		return ErrPasswordRequired
	}
	return s.repo.UnlinkSSO(ctx, userID)
}

// SignInMethods lists how the user can log in.
func (s *Service) SignInMethods(ctx context.Context, userID int64) (SignInMethods, error) {
	user, err := s.repo.UserByID(ctx, userID)
	if errors.Is(err, errUserNotFound) {
		return SignInMethods{}, ErrUnauthenticated
	}
	if err != nil {
		return SignInMethods{}, err
	}
	linked, err := s.repo.HasSSO(ctx, userID)
	if err != nil {
		return SignInMethods{}, err
	}
	return SignInMethods{Password: user.PasswordHash != "", SSO: linked}, nil
}

// Limits of RegisterBody.
const (
	maxUsernameLength    = 24
	maxDisplayNameLength = 32
)

// newSSOUser describes the account of a user who logs in for the first time.
func newSSOUser(ext ExternalIdentity) NewUser {
	u := NewUser{Username: ssoUsername(ext.Username), Locale: ext.Locale}
	// Other players see the name as the provider writes it.
	name := []rune(strings.TrimSpace(ext.Username))
	u.DisplayName = strings.TrimSpace(string(name[:min(len(name), maxDisplayNameLength)]))
	if u.DisplayName == "" {
		u.DisplayName = u.Username
	}
	if u.Locale == "" {
		u.Locale = DefaultLocale
	}
	return u
}

var invalidUsernameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// ssoUsername turns the provider's username into one that follows our rules.
func ssoUsername(name string) string {
	name = truncate(invalidUsernameChars.ReplaceAllString(strings.TrimSpace(name), "-"), maxUsernameLength)
	if len(strings.Trim(name, "-")) < 3 {
		return "user-" + strings.ToLower(rand.Text()[:8])
	}
	return name
}
