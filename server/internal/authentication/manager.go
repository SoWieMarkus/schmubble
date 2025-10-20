package authentication

import (
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthenticationManagerInterface interface {
	CreateJWTToken(userId int64) *string
	HashPassword(password string) *string
	ComparePassword(hashedPassword, password string) bool
}

type AuthenticationManager struct {
	config *config.AuthenticationConfig
}

func NewAuthenticationManager(cfg *config.AuthenticationConfig) *AuthenticationManager {
	return &AuthenticationManager{config: cfg}
}

func (m *AuthenticationManager) CreateJWTToken(userId int64) *string {
	expiresIn := time.Duration(m.config.TokenExpiryHours) * time.Hour
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"userId": userId,
			"exp":    time.Now().Add(expiresIn).Unix(),
		},
	)
	secret := []byte(m.config.JWTSecret)
	tokenString, err := token.SignedString(secret)
	if err != nil {
		slog.Error("failed to sign JWT token", "error", err)
		return nil
	}
	return &tokenString
}

func (m *AuthenticationManager) HashPassword(password string) *string {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil
	}
	hashedPassword := string(hashedBytes)
	return &hashedPassword
}

func (m *AuthenticationManager) ComparePassword(hashedPassword, password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		return false
	}
	return true
}
