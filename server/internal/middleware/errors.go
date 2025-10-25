package middleware

import (
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/errors"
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

		slog.Error("handling error", "error", err)

		switch err := err.(type) {
		case *echo.HTTPError:
			// If it's already an HTTPError, just return it
			return err
		case *errors.Error:
			// If it's a custom error, return a standardized JSON response
			return err.HttpError()
		default:
			return errors.InternalServerError.HttpError()
		}
	}
}
