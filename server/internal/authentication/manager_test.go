package authentication

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
)

func TestJWTAuthenticationManager_CreateToken(t *testing.T) {
	cfg := &config.AuthenticationConfig{
		JWTSecret:        "testsecret",
		TokenExpiryHours: 1,
	}
	manager := NewJWTAuthenticationManager(cfg)
	userId := int64(12345)

	token, err := manager.CreateToken(userId)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if token == nil {
		t.Fatalf("Expected token, got nil")
	}
}
