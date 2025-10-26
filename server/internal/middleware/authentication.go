package middleware

import (
	"net/http"
	"strings"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/labstack/echo/v4"
)

// Retrieves the user_id from the context and validates it.
// Returns the user_id or an error if the user is not authenticated.
func GetAuthenticatedUser(c echo.Context) (int64, error) {
	userID, ok := c.Get("user_id").(int64)
	if !ok || userID == 0 {
		return 0, echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
	return userID, nil
}

// Middleware function that requires authentication
func RequiresAuthentication(generator authentication.TokenGenerator) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Check if Authorization header is present
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				// No token provided, set user_id to nil and continue
				c.Set("user_id", nil)
				return next(c)
			}

			// Extract the token from the header
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				// Invalid format, set user_id to nil and continue
				c.Set("user_id", nil)
				return next(c)
			}
			token := parts[1]

			// Decode and validate the JWT token
			userID, err := generator.Validate(token)
			if err != nil {
				// Invalid token, set user_id to nil and continue
				c.Set("user_id", nil)
				return next(c)
			}

			// Add userID to the context
			c.Set("user_id", userID)

			// Call the next handler
			return next(c)
		}
	}
}
