package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

var anna = ExternalIdentity{Issuer: "https://id.example", Subject: "1", Username: "anna"}

func TestSSOCreatesAnAccountOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	first, err := s.LoginSSO(ctx, anna, client)
	if err != nil {
		t.Fatal(err)
	}
	renamed := anna
	renamed.Username = "anna2"
	second, err := s.LoginSSO(ctx, renamed, client)
	if err != nil {
		t.Fatal(err)
	}
	if first.Identity.UserID != second.Identity.UserID || second.Identity.Username != "anna" {
		t.Fatalf("expected the same account, got %+v and %+v", first.Identity, second.Identity)
	}
	// The same subject at another provider is somebody else.
	other := ExternalIdentity{Issuer: "https://other.example", Subject: "1", Username: "bob"}
	if issued, err := s.LoginSSO(ctx, other, client); err != nil || issued.Identity.UserID == first.Identity.UserID {
		t.Fatalf("providers got mixed up: %+v %v", issued.Identity, err)
	}
	// No password is not an empty password.
	for _, password := range []string{"", "x"} {
		if _, err := s.Login(ctx, "anna", password, client); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("password %q: got %v", password, err)
		}
	}
}

func TestSSODoesNotTakeOverAccounts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)

	owner, err := s.Register(ctx, Registration{Username: "Anna", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoginSSO(ctx, anna, client); !errors.Is(err, ErrSSOUsernameTaken) {
		t.Fatalf("expected username taken, got %v", err)
	}
	if err := s.LinkSSO(ctx, owner.Identity.UserID, anna); err != nil {
		t.Fatal(err)
	}
	issued, err := s.LoginSSO(ctx, anna, client)
	if err != nil || issued.Identity.UserID != owner.Identity.UserID {
		t.Fatalf("linked login: %+v %v", issued.Identity, err)
	}

	// One provider user per account and the other way around.
	bob, err := s.Register(ctx, Registration{Username: "bob", Password: "correct horse"}, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.LinkSSO(ctx, bob.Identity.UserID, anna); !errors.Is(err, ErrSSOAlreadyLinked) {
		t.Fatalf("expected already linked, got %v", err)
	}

	if err := s.UnlinkSSO(ctx, owner.Identity.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoginSSO(ctx, anna, client); !errors.Is(err, ErrSSOUsernameTaken) {
		t.Fatalf("unlinked login still works: %v", err)
	}
}

func TestAccountWithoutPassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)
	now := time.Now().UTC()
	s.now = func() time.Time { return now }

	issued, err := s.LoginSSO(ctx, anna, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UnlinkSSO(ctx, issued.Identity.UserID); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("the only login must not be removed, got %v", err)
	}

	now = now.Add(time.Hour)
	id, _, err := s.Authenticate(ctx, issued.Token)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteAccount(ctx, id, ""); !errors.Is(err, ErrReauthRequired) {
		t.Fatalf("delete with an old login: got %v", err)
	}
	if err := s.ChangePassword(ctx, id, "", "correct horse"); !errors.Is(err, ErrReauthRequired) {
		t.Fatalf("set password with an old login: got %v", err)
	}

	fresh, err := s.LoginSSO(ctx, anna, client)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassword(ctx, fresh.Identity, "", "correct horse"); err != nil {
		t.Fatal(err)
	}
	// From now on the password is needed, however fresh the login is.
	if err := s.DeleteAccount(ctx, fresh.Identity, ""); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("delete without password: got %v", err)
	}
	if err := s.UnlinkSSO(ctx, fresh.Identity.UserID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteAccount(ctx, fresh.Identity, "correct horse"); err != nil {
		t.Fatal(err)
	}
}

func TestSSOUsername(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"markus":                               "markus",
		"Anna Müller":                          "Anna-M-ller",
		"a@b.de":                               "a-b.de",
		"abcdefghijklmnopqrstuvwxyz0123456789": "abcdefghijklmnopqrstuvwx",
	} {
		if got := ssoUsername(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	for _, in := range []string{"", "ab", "用户名"} {
		if got := ssoUsername(in); len(got) != len("user-")+8 {
			t.Errorf("%q: got %q", in, got)
		}
	}
}

func TestNewSSOUser(t *testing.T) {
	t.Parallel()
	got := newSSOUser(ExternalIdentity{Username: " Anna Müller ", Locale: "de"})
	if want := (NewUser{Username: "Anna-M-ller", DisplayName: "Anna Müller", Locale: "de"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	got = newSSOUser(ExternalIdentity{})
	if got.DisplayName != got.Username || got.Locale != DefaultLocale {
		t.Errorf("unexpected defaults: %+v", got)
	}
	if got = newSSOUser(ExternalIdentity{Username: strings.Repeat("ü", 40)}); got.DisplayName != strings.Repeat("ü", 32) {
		t.Errorf("display name %q", got.DisplayName)
	}
}

func TestAppCode(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newTestService(t, true)
	now := time.Now().UTC()
	s.now = func() time.Time { return now }
	verifier := strings.Repeat("v", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	code := s.IssueAppCode(anna, challenge)
	issued, err := s.LoginApp(ctx, code, verifier, client)
	if err != nil || issued.Identity.Username != "anna" {
		t.Fatalf("got %+v, %v", issued.Identity, err)
	}
	if _, err := s.LoginApp(ctx, code, verifier, client); !errors.Is(err, ErrSSOCodeInvalid) {
		t.Fatalf("code worked twice: %v", err)
	}

	// Another app that got hold of the code does not know the verifier, and
	// its try uses the code up.
	code = s.IssueAppCode(anna, challenge)
	if _, err := s.LoginApp(ctx, code, strings.Repeat("x", 43), client); !errors.Is(err, ErrSSOCodeInvalid) {
		t.Fatalf("wrong verifier: %v", err)
	}
	if _, err := s.LoginApp(ctx, code, verifier, client); !errors.Is(err, ErrSSOCodeInvalid) {
		t.Fatalf("code survived a wrong verifier: %v", err)
	}

	code = s.IssueAppCode(anna, challenge)
	now = now.Add(appCodeTTL + time.Second)
	if _, err := s.LoginApp(ctx, code, verifier, client); !errors.Is(err, ErrSSOCodeInvalid) {
		t.Fatalf("expired code: %v", err)
	}

	s.IssueAppCode(anna, challenge)
	now = now.Add(appCodeTTL + time.Second)
	s.IssueAppCode(anna, challenge)
	if n := len(s.appLogins.waiting); n != 1 {
		t.Fatalf("expired codes pile up: %d", n)
	}
}

func TestReturnURL(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"/login?next=%2Ftags":   "/login?next=%2Ftags&ssoError=sso_username_taken",
		"/login?ssoError=old":   "/login?ssoError=sso_username_taken",
		"/join#token":           "/join?ssoError=sso_username_taken#token",
		"https://evil.example/": "/?ssoError=sso_username_taken",
		"//evil.example":        "/?ssoError=sso_username_taken",
		"/%2Fevil.example":      "/?ssoError=sso_username_taken",
		`/\evil.example`:        "/?ssoError=sso_username_taken",
		"javascript:alert(1)":   "/?ssoError=sso_username_taken",
		"":                      "/?ssoError=sso_username_taken",
	} {
		if got := returnURL(in, ErrSSOUsernameTaken); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if got := returnURL("/settings", nil); got != "/settings" {
		t.Errorf("got %q", got)
	}
}
