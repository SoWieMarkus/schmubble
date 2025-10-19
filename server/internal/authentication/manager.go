package authentication

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

type AuthenticationManager interface {
	CreateToken(userId int64) (*string, error)
}

type JWTAuthenticationManager struct {
	config *config.AuthenticationConfig
}

func NewJWTAuthenticationManager(cfg *config.AuthenticationConfig) *JWTAuthenticationManager {
	return &JWTAuthenticationManager{config: cfg}
}

func (m *JWTAuthenticationManager) CreateToken(userId int64) (*string, error) {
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
		return nil, err
	}
	return &tokenString, nil
}
