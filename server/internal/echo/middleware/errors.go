package middleware

import (
	"log/slog"
	"strconv"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/errors"

	"github.com/labstack/echo/v4"
)

// Handle custom errors and return standardized JSON responses
func Errors(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Call the next handler in the chain
		err := next(c)

		// If no error occurred, return nil
		if err == nil {
			return nil
		}

		switch err := err.(type) {
		case *echo.HTTPError:
			slog.Error("handling echo HTTP error", "status", err.Code, "message", err.Message)
			return echo.NewHTTPError(err.Code, map[string]any{
				"status": err.Code,
				"code":   strconv.Itoa(err.Code),
				"error":  err.Message,
			})
		case *errors.Error:
			// If it's a custom error, return a standardized JSON response
			slog.Error("handling error", "status", err.Status, "code", err.Code, "message", err.Message)
			return echo.NewHTTPError(err.Status, map[string]any{
				"error":  err.Message,
				"code":   err.Code,
				"status": err.Status,
			})
		default:
			slog.Error("handling unknown error", "error", err)
			return echo.NewHTTPError(500, map[string]any{
				"error":  "An internal server error occurred",
				"code":   "internal_server_error",
				"status": 500,
			})
		}
	}
}
