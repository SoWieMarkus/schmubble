package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
)

func newTestService(t *testing.T, registration bool) *Service {
	t.Helper()
	st := storetest.New(t)
	return NewService(NewRepository(st), metrics.New("test", nil), Config{
		PasswordRegistrationEnabled: registration,
		PasswordLoginEnabled:        true,
		SessionTTL:                  24 * time.Hour,
	})
}

var client = ClientInfo{UserAgent: "test", IP: "127.0.0.1"}

func TestPasswordHashRoundTrip(t *testing.T) {
	t.Parallel()
	hash, err := hashPassword("hunter22")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := verifyPassword("hunter22", hash); err != nil || !ok {
		t.Fatalf("correct password rejected: %v", err)
	}
	if ok, _ := verifyPassword("hunter23", hash); ok {
		t.Fatal("wrong password accepted")
	}
	if _, err := verifyPassword("x", "$bcrypt$nope"); !errors.Is(err, errMalformedHash) {
		t.Fatalf("expected malformed hash error, got %v", err)
	}
}

func TestRegisterAndLogin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	issued, err := s.Register(ctx, Registration{Username: "Markus", Password: "correct horse"}, client)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if issued.Token == "" || issued.Identity.Username != "Markus" {
		t.Fatalf("unexpected issued session: %+v", issued)
	}

	// Usernames are case insensitive.
	if _, err := s.Register(ctx, Registration{Username: "markus", Password: "other password"}, client); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("expected username taken, got %v", err)
	}

	login, err := s.Login(ctx, "MARKUS", "correct horse", client)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	id, _, err := s.Authenticate(ctx, login.Token)
	if err != nil || id.UserID != issued.Identity.UserID {
		t.Fatalf("authenticate: %v %+v", err, id)
	}

	if _, err := s.Login(ctx, "markus", "wrong", client); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
	if _, err := s.Login(ctx, "nobody", "wrong", client); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials for unknown user, got %v", err)
	}
}

func TestRegistrationDisabled(t *testing.T) {
	t.Parallel()
	s := newTestService(t, false)
	if _, err := s.Register(context.Background(), Registration{Username: "markus", Password: "correct horse"}, client); !errors.Is(err, ErrPasswordRegistrationClosed) {
		t.Fatalf("expected registration closed, got %v", err)
	}
}

func TestPasswordLoginDisabled(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)
	issued, err := s.Register(ctx, Registration{Username: "anna", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.PasswordRegistrationEnabled = false
	s.cfg.PasswordLoginEnabled = false

	if _, err := s.Login(ctx, "anna", "correct horse", client); !errors.Is(err, ErrPasswordLoginClosed) {
		t.Fatalf("expected password login closed, got %v", err)
	}
	// Running sessions survive, so their users can still link the provider.
	if _, _, err := s.Authenticate(ctx, issued.Token); err != nil {
		t.Fatal(err)
	}
	if err := s.LinkSSO(ctx, issued.Identity.UserID, anna); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoginSSO(ctx, anna, client); err != nil {
		t.Fatal(err)
	}
	// The password no longer lets anyone in, the provider has to stay.
	if err := s.UnlinkSSO(ctx, issued.Identity.UserID); !errors.Is(err, ErrPasswordLoginClosed) {
		t.Fatalf("unlinked the only login: %v", err)
	}
}

func TestSessionExpiryAndSliding(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }

	issued, err := s.Register(ctx, Registration{Username: "markus", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}

	// Within the touch interval nothing is written.
	now = now.Add(time.Minute)
	if _, extended, err := s.Authenticate(ctx, issued.Token); err != nil || !extended.IsZero() {
		t.Fatalf("expected no extension: %v %v", err, extended)
	}

	// Later uses slide the expiry.
	now = now.Add(20 * time.Hour)
	_, extended, err := s.Authenticate(ctx, issued.Token)
	if err != nil || !extended.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("expected extension to %v, got %v (%v)", now.Add(24*time.Hour), extended, err)
	}

	// Past the TTL the session is gone.
	now = now.Add(25 * time.Hour)
	if _, _, err := s.Authenticate(ctx, issued.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected expired session, got %v", err)
	}
	if n, err := s.PurgeExpiredSessions(ctx); err != nil || n != 1 {
		t.Fatalf("expected one purged session, got %d (%v)", n, err)
	}
}

func TestChangePasswordLogsOutOtherSessions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	first, err := s.Register(ctx, Registration{Username: "markus", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Login(ctx, "markus", "correct horse", client)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.ChangePassword(ctx, first.Identity, "wrong", "new password"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("expected wrong password, got %v", err)
	}
	if err := s.ChangePassword(ctx, first.Identity, "correct horse", "new password"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Authenticate(ctx, first.Token); err != nil {
		t.Fatalf("current session must survive: %v", err)
	}
	if _, _, err := s.Authenticate(ctx, second.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("other session must be gone, got %v", err)
	}
	if _, err := s.Login(ctx, "markus", "new password", client); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}

func TestRevokeSessionIsScopedToUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	alice, err := s.Register(ctx, Registration{Username: "alice", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.Register(ctx, Registration{Username: "bob", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeSession(ctx, bob.Identity.UserID, alice.Identity.SessionID); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("bob must not revoke alice's session, got %v", err)
	}
	sessions, err := s.Sessions(ctx, alice.Identity.UserID)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("expected one session, got %d (%v)", len(sessions), err)
	}
	if err := s.RevokeSession(ctx, alice.Identity.UserID, alice.Identity.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Authenticate(ctx, alice.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("revoked session still works: %v", err)
	}
}

func TestDeleteAccount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	issued, err := s.Register(ctx, Registration{Username: "markus", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteAccount(ctx, issued.Identity, "wrong"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password must not delete the account, got %v", err)
	}
	if err := s.DeleteAccount(ctx, issued.Identity, "correct horse"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Authenticate(ctx, issued.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("session of deleted user still works: %v", err)
	}
}

func TestRegisterDefaults(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	plain, err := s.Register(ctx, Registration{Username: " markus ", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	if plain.Identity.Username != "markus" || plain.Identity.DisplayName != "markus" {
		t.Fatalf("expected trimmed username as display name, got %+v", plain.Identity)
	}
	if plain.Identity.Locale != DefaultLocale || plain.Identity.Avatar != "default" {
		t.Fatalf("expected default locale and avatar, got %+v", plain.Identity)
	}

	custom, err := s.Register(ctx, Registration{Username: "anna", Password: "correct horse", DisplayName: " Anna B. ", Locale: "de"}, client)
	if err != nil {
		t.Fatal(err)
	}
	if custom.Identity.DisplayName != "Anna B." || custom.Identity.Locale != "de" {
		t.Fatalf("expected custom display name and locale, got %+v", custom.Identity)
	}
}
