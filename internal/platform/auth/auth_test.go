package auth

import (
	"testing"
	"time"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("s3cret-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "s3cret-password" {
		t.Fatal("password was not hashed")
	}
	if !CheckPassword(hash, "s3cret-password") {
		t.Error("CheckPassword returned false for correct password")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Error("CheckPassword returned true for wrong password")
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	m := NewTokenManager("test-secret", 15*time.Minute, time.Hour)
	token, err := m.GenerateAccessToken(42, "user")
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	claims, err := m.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Role != "user" {
		t.Errorf("Role = %q, want user", claims.Role)
	}
}

func TestParseAccessTokenRejectsWrongSecret(t *testing.T) {
	issuer := NewTokenManager("secret-a", 15*time.Minute, time.Hour)
	verifier := NewTokenManager("secret-b", 15*time.Minute, time.Hour)

	token, err := issuer.GenerateAccessToken(1, "user")
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if _, err := verifier.ParseAccessToken(token); err == nil {
		t.Error("expected error for token signed with different secret")
	}
}

func TestParseAccessTokenRejectsExpired(t *testing.T) {
	m := NewTokenManager("test-secret", -time.Minute, time.Hour)
	token, err := m.GenerateAccessToken(1, "user")
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if _, err := m.ParseAccessToken(token); err == nil {
		t.Error("expected error for expired token")
	}
}

func TestRefreshTokenHashing(t *testing.T) {
	raw, hash, err := GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken: %v", err)
	}
	if raw == "" || hash == "" {
		t.Fatal("empty token or hash")
	}
	if raw == hash {
		t.Fatal("raw token must not equal its hash")
	}
	if HashRefreshToken(raw) != hash {
		t.Error("HashRefreshToken is not deterministic")
	}
}
