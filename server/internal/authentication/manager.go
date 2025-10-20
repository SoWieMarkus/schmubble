package authentication

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthenticationManagerInterface interface {
	CreateJWTToken(userId int64) (*string, error)
	HashPassword(password string) (*string, error)
	ComparePassword(hashedPassword, password string) error
}

type AuthenticationManager struct {
	config *config.AuthenticationConfig
}

func NewAuthenticationManager(cfg *config.AuthenticationConfig) *AuthenticationManager {
	return &AuthenticationManager{config: cfg}
}

func (m *AuthenticationManager) CreateJWTToken(userId int64) (*string, error) {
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

func (m *AuthenticationManager) HashPassword(password string) (*string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	hashedPassword := string(hashedBytes)
	return &hashedPassword, nil
}

func (m *AuthenticationManager) ComparePassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
