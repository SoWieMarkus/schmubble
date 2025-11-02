package security

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/config"
	"github.com/golang-jwt/jwt/v5"
)

func TestJsonWebTokenGenerator_NewJsonWebTokenGenerator(t *testing.T) {
	config := &config.AuthenticationConfig{}

	generator := NewJsonWebTokenGenerator(config)

	if generator == nil {
		t.Fatalf("expected generator not to be nil")
	}
	if generator.config != config {
		t.Fatalf("expected config of generator to match given one")
	}
}

func TestJsonWebTokenGenerator_GenerateAndValidate(t *testing.T) {
	config := &config.AuthenticationConfig{
		JWTSecret:        "secrets",
		TokenExpiryHours: 1,
	}

	generator := NewJsonWebTokenGenerator(config)

	exampleUserID := int64(123)

	token, err := generator.Generate(exampleUserID)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if token == nil {
		t.Fatalf("expected token not to be nil")
		return
	}

	userID, err := generator.Validate(*token)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if userID != exampleUserID {
		t.Errorf("expected user_id = %d, got = %d ", exampleUserID, userID)
	}
}

func TestJsonWebTokenGenerator_Validate(t *testing.T) {
	config := &config.AuthenticationConfig{
		JWTSecret:        "secrets",
		TokenExpiryHours: -1,
	}

	generator := NewJsonWebTokenGenerator(config)

	token, err := generator.Generate(1)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if token == nil {
		t.Fatalf("expected token not to be nil")
		return
	}

	userID, err := generator.Validate(*token)
	if err == jwt.ErrTokenExpired {
		t.Errorf("expected error since token is expired")
	}
	if userID != 0 {
		t.Errorf("expected user_id = %d, got = %d ", 0, userID)
	}

	if _, err := generator.Validate("mock-token"); err == nil {
		t.Errorf("expected mock-token not to be valid")
	}
}
