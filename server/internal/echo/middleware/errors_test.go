package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/testlib"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/errors"
	"github.com/labstack/echo/v4"
)

func TestErrorsMiddleware(t *testing.T) {
	e := echo.New()

	// Define a test handler that triggers different types of errors
	testHandler := func(errToReturn error) echo.HandlerFunc {
		return func(c echo.Context) error {
			return errToReturn
		}
	}

	tests := []struct {
		name          string
		handlerError  error
		expectedError error
	}{
		{
			name:         "Handle echo.HTTPError",
			handlerError: echo.NewHTTPError(http.StatusBadRequest, "bad request"),
			expectedError: echo.NewHTTPError(http.StatusBadRequest, map[string]any{
				"status": http.StatusBadRequest,
				"code":   "400",
				"error":  "bad request",
			}),
		},
		{
			name: "Handle custom errors.Error",
			handlerError: &errors.Error{
				Status:  http.StatusUnauthorized,
				Code:    "unauthorized",
				Message: "authentication required",
			},
			expectedError: echo.NewHTTPError(http.StatusUnauthorized, map[string]any{
				"status": http.StatusUnauthorized,
				"code":   "unauthorized",
				"error":  "authentication required",
			}),
		},
		{
			name:         "Handle unknown error",
			handlerError: fmt.Errorf("some unexpected error"),
			expectedError: echo.NewHTTPError(http.StatusInternalServerError, map[string]any{
				"status": http.StatusInternalServerError,
				"code":   "internal_server_error",
				"error":  "An internal server error occurred",
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Wrap the test handler with the Errors middleware
			handler := Errors(testHandler(tt.handlerError))

			// Create a test request and response recorder
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			// Call the handler
			err := handler(c)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Fatalf("Expected error %v, got %v", tt.expectedError, err)
			}
		})
	}
}
