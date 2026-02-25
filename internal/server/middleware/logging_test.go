package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/labstack/echo/v5"
)

type TestLogHandler struct {
	Logs []map[string]interface{}
}

func (h *TestLogHandler) Enabled(_ context.Context, level slog.Level) bool {
	return true
}

func (h *TestLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *TestLogHandler) WithGroup(name string) slog.Handler {
	return h
}

func (h *TestLogHandler) Handle(_ context.Context, r slog.Record) error {
	logEntry := make(map[string]interface{})
	r.Attrs(func(attr slog.Attr) bool {
		logEntry[attr.Key] = attr.Value.Any()
		return true
	})
	logEntry["message"] = r.Message
	h.Logs = append(h.Logs, logEntry)
	return nil
}

func Test_Logging(t *testing.T) {
	// Create a custom log handler to capture logs
	logHandler := &TestLogHandler{}
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// Create a new Echo instance
	e := echo.New()

	// Define a test handler
	testHandler := func(c *echo.Context) error {
		// Simulate setting a user_id in the context
		c.Set("user_id", int64(42))
		return c.String(http.StatusOK, "OK")
	}

	// Wrap the test handler with the Logging middleware
	handler := Logging(testHandler)

	// Create a test request and response recorder
	req := httptest.NewRequest(http.MethodGet, "/test?foo=bar", nil)
	req.Header.Set("User-Agent", "TestAgent")
	rec := httptest.NewRecorder()
	req.RemoteAddr = "192.168.1.1:12345"
	c := e.NewContext(req, rec)

	// Call the handler
	err := handler(c)
	if err != nil {
		t.Fatalf("Handler returned an error: %v", err)
	}

	// Verify that a log entry was created
	if len(logHandler.Logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logHandler.Logs))
	}
	logEntry := logHandler.Logs[0]
	if logEntry["method"] != "GET" {
		t.Errorf("Expected method GET, got %v", logEntry["method"])
	}
	if logEntry["path"] != "/test" {
		t.Errorf("Expected path /test, got %v", logEntry["path"])
	}

	expectedQuery := url.Values{"foo": []string{"bar"}}
	query, ok := logEntry["query"].(url.Values)
	if !ok {
		t.Errorf("Expected query %v, got %v", expectedQuery, logEntry["query"])
	}
	if !reflect.DeepEqual(query, expectedQuery) {
		t.Errorf("Expected query %v, got %v", expectedQuery, query)
	}

	if logEntry["status"] != "200" {
		t.Errorf("Expected status 200, got %v", logEntry["status"])
	}
	if logEntry["user"] != "42" {
		t.Errorf("Expected user 42, got %v", logEntry["user"])
	}

	if logEntry["latency"] == "" {
		t.Errorf("Expected latency to be set, got empty string")
	}
	if logEntry["remote_ip"] != "192.168.1.1" {
		t.Errorf("Expected remote_ip 192.168.1.1, got %v", logEntry["remote_ip"])
	}

}
