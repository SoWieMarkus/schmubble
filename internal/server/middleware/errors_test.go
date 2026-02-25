package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/shared/errors"
	"github.com/labstack/echo/v5"
)

func TestErrorsMiddleware(t *testing.T) {
	e := echo.New()

	// Define a test handler that triggers different types of errors
	testHandler := func(errToReturn error) echo.HandlerFunc {
		return func(c *echo.Context) error {
			return errToReturn
		}
	}

	tests := []struct {
		name           string
		handlerError   error
		expectedStatus int
		expectedBody   map[string]any
	}{
		{
			name:           "Handle echo.HTTPError",
			handlerError:   echo.NewHTTPError(http.StatusBadRequest, "bad request"),
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]any{
				"status": float64(http.StatusBadRequest),
				"code":   "400",
				"error":  "bad request",
			},
		},
		{
			name: "Handle custom errors.Error",
			handlerError: &errors.Error{
				Status:  http.StatusUnauthorized,
				Code:    "unauthorized",
				Message: "authentication required",
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody: map[string]any{
				"status": float64(http.StatusUnauthorized),
				"code":   "unauthorized",
				"error":  "authentication required",
			},
		},
		{
			name:           "Handle unknown error",
			handlerError:   fmt.Errorf("some unexpected error"),
			expectedStatus: http.StatusInternalServerError,
			expectedBody: map[string]any{
				"status": float64(http.StatusInternalServerError),
				"code":   "internal_server_error",
				"error":  "An internal server error occurred",
			},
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
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			// Check the status code
			if rec.Code != tt.expectedStatus {
				t.Fatalf("Expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// Check the response body
			var responseBody map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &responseBody); err != nil {
				t.Fatalf("Failed to unmarshal response body: %v", err)
			}

			for key, expectedValue := range tt.expectedBody {
				actualValue, ok := responseBody[key]
				if !ok {
					t.Fatalf("Expected key %s not found in response", key)
				}
				if actualValue != expectedValue {
					t.Fatalf("Expected %s=%v, got %v", key, expectedValue, actualValue)
				}
			}
		})
	}
}
