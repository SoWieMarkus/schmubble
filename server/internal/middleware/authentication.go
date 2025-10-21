package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type AuthenticationMiddleware struct {
	generator authentication.TokenGenerator
}

func NewAuthMiddleware(generator authentication.TokenGenerator) *AuthenticationMiddleware {
	return &AuthenticationMiddleware{
		generator: generator,
	}
}

func (m *AuthenticationMiddleware) RequiresAuthentication(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Check if Authorization header is present
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization header")
		}

		// Extract the token from the header
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid authorization header format")
		}
		token := parts[1]

		// Decode and validate the JWT token
		userID, err := m.generator.Validate(token)
		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				return echo.NewHTTPError(http.StatusUnauthorized, "token expired")
			}
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
		}

		// Add userID to the context
		c.Set("userID", userID)

		// Call the next handler
		return next(c)
	}
}
