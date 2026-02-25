package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/testlib"
	"github.com/labstack/echo/v5"
)

func Test_GetAuthenticatedUser(t *testing.T) {
	tests := []struct {
		name           string
		contextUserID  any
		expectedUserID int64
		expectError    bool
	}{
		{
			name:           "Valid user ID",
			contextUserID:  int64(42),
			expectedUserID: 42,
			expectError:    false,
		},
		{
			name:           "Missing user ID",
			contextUserID:  nil,
			expectedUserID: 0,
			expectError:    true,
		},
		{
			name:           "Invalid user ID type",
			contextUserID:  "not-an-int",
			expectedUserID: 0,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := echo.New().NewContext(nil, nil)
			c.Set("user_id", tt.contextUserID)

			userID, err := GetAuthenticatedUser(c)
			if (err != nil) != tt.expectError {
				t.Fatalf("Expected error: %v, got: %v", tt.expectError, err)
			}
			if userID != tt.expectedUserID {
				t.Fatalf("Expected userID %d, got %d", tt.expectedUserID, userID)
			}
		})
	}
}

func Test_RequiresAuthentication(t *testing.T) {
	tests := []struct {
		name              string
		authHeader        string
		expectedContextID any
	}{
		{
			name:              "Valid token",
			authHeader:        "Bearer valid-token",
			expectedContextID: int64(42),
		},
		{
			name:              "Missing Authorization header",
			authHeader:        "",
			expectedContextID: nil,
		},
		{
			name:              "Invalid token format",
			authHeader:        "InvalidFormat",
			expectedContextID: nil,
		},
		{
			name:              "Invalid token",
			authHeader:        "Bearer invalid-token",
			expectedContextID: nil,
		},
	}

	generator := &testlib.MockTokenGenerator{
		MockValidateFunc: func(token string) (int64, error) {
			if token == "valid-token" {
				return 42, nil
			}
			return 0, echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
		},
	}
	middleware := RequiresAuthentication(generator)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			handler := middleware(func(c *echo.Context) error {
				return nil
			})

			if err := handler(c); err != nil {
				t.Fatalf("Handler returned error: %v", err)
			}

			userID := c.Get("user_id")
			if userID != tt.expectedContextID {
				t.Fatalf("Expected context user_id %v, got %v", tt.expectedContextID, userID)
			}
		})
	}
}
