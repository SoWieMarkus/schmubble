package errors

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

type Error struct {
	Status  int
	Message string
	Code    string
}

func NewError(status int, code string, message string) Error {
	return Error{
		Status:  status,
		Message: message,
		Code:    code,
	}
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) HttpError() *echo.HTTPError {
	return echo.NewHTTPError(e.Status, map[string]any{
		"error":  e.Message,
		"code":   e.Code,
		"status": strconv.Itoa(e.Status),
	})
}

var InternalServerError = NewError(500, "internal_server_error", "An internal server error occurred")
