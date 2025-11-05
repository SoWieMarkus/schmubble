package middleware

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
)

func Logging(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Start timer
		start := time.Now()

		err := next(c)

		// Calculate response time
		duration := time.Since(start)

		// Get the user of the request
		user := c.Request().UserAgent()
		if userID, ok := c.Get("user_id").(int64); ok {
			user = strconv.FormatInt(userID, 10)
		}

		// Get the status of the response
		status := c.Response().Status
		if httpErr, ok := err.(*echo.HTTPError); ok {
			status = httpErr.Code
		} else if err != nil {
			status = 500
		}

		slog.Info("Received Request",
			"method", c.Request().Method,
			"path", c.Request().URL.Path,
			"query", c.QueryParams(),
			"status", strconv.Itoa(status),
			"latency", duration.String(),
			"remote_ip", c.RealIP(),
			"user", user,
		)

		// Return the error (if any) to the caller
		return err
	}
}
