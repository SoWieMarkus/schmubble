package authentication

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

type TokenGenerator interface {
	Generate(userID int64) (*string, error)
	Validate(token string) (int64, error)
}

type JsonWebTokenGenerator struct {
	config *config.AuthenticationConfig
}

func NewJsonWebTokenGenerator(config *config.AuthenticationConfig) *JsonWebTokenGenerator {
	return &JsonWebTokenGenerator{
		config: config,
	}
}

func (m *JsonWebTokenGenerator) Generate(userID int64) (*string, error) {
	expiresIn := time.Duration(m.config.TokenExpiryHours) * time.Hour
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": userID,
			"exp":     time.Now().Add(expiresIn).Unix(),
		},
	)
	secret := []byte(m.config.JWTSecret)
	tokenString, err := token.SignedString(secret)
	if err != nil {
		return nil, err
	}
	return &tokenString, nil
}

func (m *JsonWebTokenGenerator) Validate(tokenString string) (int64, error) {
	secret := []byte(m.config.JWTSecret)
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenMalformed
		}
		return secret, nil
	})
	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return 0, jwt.ErrTokenInvalidClaims
	}

	// JWT store numbers as float64
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, jwt.ErrTokenMalformed
	}

	return int64(userIDFloat), nil
}
