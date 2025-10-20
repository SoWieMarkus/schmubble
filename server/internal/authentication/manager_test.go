package authentication

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
)

func TestAuthenticationManager_CreateJWTToken(t *testing.T) {
	cfg := &config.AuthenticationConfig{
		JWTSecret:        "testsecret",
		TokenExpiryHours: 1,
	}
	manager := NewAuthenticationManager(cfg)
	userId := int64(12345)

	token, err := manager.CreateJWTToken(userId)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if token == nil {
		t.Fatalf("Expected token, got nil")
	}
}
