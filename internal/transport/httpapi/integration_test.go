//go:build integration

// Package httpapi_test contains end-to-end integration tests that exercise the
// full HTTP stack against a real PostgreSQL instance started via Testcontainers.
//
// These tests are gated behind the `integration` build tag so the default
// `go test ./...` run stays fast and dependency-free. Run them with:
//
//	go test -tags=integration ./internal/transport/httpapi/...
//
// A working Docker daemon is required; the test fails fast with a clear message
// if the container cannot be started.
package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/SoWieMarkus/schmubble/internal/config"
	"github.com/SoWieMarkus/schmubble/internal/domain/game"
	"github.com/SoWieMarkus/schmubble/internal/domain/user"
	"github.com/SoWieMarkus/schmubble/internal/platform/auth"
	"github.com/SoWieMarkus/schmubble/internal/platform/database"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	appws "github.com/SoWieMarkus/schmubble/internal/platform/ws"
	"github.com/SoWieMarkus/schmubble/internal/storage/migrate"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpapi"
	transportws "github.com/SoWieMarkus/schmubble/internal/transport/ws"
)

// testEnv bundles the running server and the resources to tear down.
type testEnv struct {
	server *httptest.Server
	client *http.Client
	hub    *appws.Hub
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("schmubble"),
		tcpostgres.WithUsername("schmubble"),
		tcpostgres.WithPassword("schmubble"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start postgres container (is Docker running?): %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	cfg := &config.Config{}
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatalf("mapped port: %v", err)
	}
	portNum, err := strconv.Atoi(port.Port())
	if err != nil {
		t.Fatalf("parse mapped port %q: %v", port.Port(), err)
	}
	cfg.Database = config.DatabaseConfig{
		Host:     host,
		Port:     portNum,
		User:     "schmubble",
		Password: "schmubble",
		Name:     "schmubble",
		SSLMode:  "disable",
		MaxConns: 5,
	}
	cfg.HTTP.AllowedOrigins = []string{"http://localhost:4200"}

	pool, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := migrate.Run(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	tokens := auth.NewTokenManager("test-secret", 15*time.Minute, 24*time.Hour)
	hub := appws.NewHub(logger)
	gameService := game.NewService(pool)
	wsHandler := transportws.NewHandler(hub, tokens, logger, []string{"*"})
	gameService.SetNotifier(transportws.NewNotifier(hub, logger))
	router := httpapi.NewRouter(httpapi.Deps{
		Config:  cfg,
		Pool:    pool,
		Logger:  logger,
		Tokens:  tokens,
		Users:   user.NewService(pool, tokens),
		Games:   gameService,
		WS:      wsHandler,
		Metrics: metrics.New(),
	})

	srv := httptest.NewServer(router)
	t.Cleanup(func() {
		hub.CloseAll()
		srv.Close()
	})

	return &testEnv{server: srv, client: srv.Client(), hub: hub}
}

func TestIntegrationRegisterAndGameLifecycle(t *testing.T) {
	env := setupEnv(t)

	// Register a user and capture the access token.
	var reg struct {
		AccessToken string `json:"accessToken"`
	}
	env.postJSON(t, "/auth/register", "", map[string]string{
		"username": "alice",
		"password": "supersecret",
	}, http.StatusCreated, &reg)
	if reg.AccessToken == "" {
		t.Fatal("expected an access token from register")
	}

	// Create a game.
	var created struct {
		ID int64 `json:"id"`
	}
	env.postJSON(t, "/games", reg.AccessToken, map[string]string{
		"language": "en",
	}, http.StatusCreated, &created)
	if created.ID == 0 {
		t.Fatal("expected a game id")
	}

	// Add a bot so the game has the minimum players.
	env.postJSON(t, gamePath(created.ID, "/bots"), reg.AccessToken, map[string]any{}, http.StatusOK, nil)

	// Mark the creator ready; with a bot present this should start the game.
	var readied struct {
		State string `json:"state"`
	}
	env.postJSON(t, gamePath(created.ID, "/ready"), reg.AccessToken, map[string]any{}, http.StatusOK, &readied)

	// Fetch the game and assert it is retrievable.
	var fetched struct {
		ID    int64  `json:"id"`
		State string `json:"state"`
	}
	env.getJSON(t, gamePath(created.ID, ""), reg.AccessToken, http.StatusOK, &fetched)
	if fetched.ID != created.ID {
		t.Fatalf("fetched game id %d, want %d", fetched.ID, created.ID)
	}

	// The /metrics endpoint should be served.
	resp, err := env.client.Get(env.server.URL + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/metrics status %d, want 200", resp.StatusCode)
	}
}

func gamePath(id int64, suffix string) string {
	return "/games/" + strconv.FormatInt(id, 10) + suffix
}

// wsURL converts the test server's http:// URL to ws://.
func (e *testEnv) wsURL(token string) string {
	u := e.server.URL + "/ws?token=" + token
	// httptest.Server always uses http://, replace scheme for the WS dialer.
	return "ws" + u[len("http"):]
}

func TestIntegrationWebSocketConnect(t *testing.T) {
	env := setupEnv(t)

	// Register a user.
	var reg struct {
		AccessToken string `json:"accessToken"`
	}
	env.postJSON(t, "/auth/register", "", map[string]string{
		"username": "wsuser",
		"password": "supersecret",
	}, http.StatusCreated, &reg)

	// Connecting without a token must be rejected.
	_, _, err := websocket.Dial(context.Background(), env.wsURL(""), nil)
	if err == nil {
		t.Fatal("expected error when connecting without token, got nil")
	}

	// Connecting with an invalid token must also be rejected.
	_, _, err = websocket.Dial(context.Background(), env.wsURL("not-a-valid-token"), nil)
	if err == nil {
		t.Fatal("expected error when connecting with invalid token, got nil")
	}

	// Connecting with a valid token must succeed and the hub must register the connection.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, env.wsURL(reg.AccessToken), nil)
	if err != nil {
		t.Fatalf("websocket dial: %v", err)
	}

	// Give the hub a moment to register the connection.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if env.hub.ConnectionCount() == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if env.hub.ConnectionCount() != 1 {
		t.Fatalf("hub connection count = %d, want 1", env.hub.ConnectionCount())
	}

	conn.Close(websocket.StatusNormalClosure, "")

	// After closing, the hub must unregister the connection.
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if env.hub.ConnectionCount() == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if env.hub.ConnectionCount() != 0 {
		t.Fatalf("hub connection count = %d after close, want 0", env.hub.ConnectionCount())
	}
}

func TestIntegrationWebSocketReceivesGameStartedEvent(t *testing.T) {
	env := setupEnv(t)

	// Register a user.
	var reg struct {
		AccessToken string `json:"accessToken"`
	}
	env.postJSON(t, "/auth/register", "", map[string]string{
		"username": "evtuser",
		"password": "supersecret",
	}, http.StatusCreated, &reg)

	// Connect to WS before creating the game so the connection is live when the
	// event fires.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, env.wsURL(reg.AccessToken), nil)
	if err != nil {
		t.Fatalf("websocket dial: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	// Create a game, add a bot, then mark ready — this starts the game and
	// triggers a game_started event for the creator.
	var created struct {
		ID int64 `json:"id"`
	}
	env.postJSON(t, "/games", reg.AccessToken, map[string]string{"language": "en"}, http.StatusCreated, &created)
	env.postJSON(t, gamePath(created.ID, "/bots"), reg.AccessToken, map[string]any{}, http.StatusOK, nil)
	env.postJSON(t, gamePath(created.ID, "/ready"), reg.AccessToken, map[string]any{}, http.StatusOK, nil)

	// Read the next message from the connection; it must be the game_started event.
	_, msg, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("ws read: %v", err)
	}

	var event struct {
		Type   string `json:"type"`
		GameID int64  `json:"gameId"`
	}
	if err := json.Unmarshal(msg, &event); err != nil {
		t.Fatalf("unmarshal ws message %q: %v", msg, err)
	}
	if event.Type != "game_started" {
		t.Fatalf("event type = %q, want %q", event.Type, "game_started")
	}
	if event.GameID != created.ID {
		t.Fatalf("event gameId = %d, want %d", event.GameID, created.ID)
	}
}

func (e *testEnv) postJSON(t *testing.T, path, token string, body any, wantStatus int, out any) {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, e.server.URL+path, bytes.NewReader(data))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	e.do(t, req, wantStatus, out)
}

func (e *testEnv) getJSON(t *testing.T, path, token string, wantStatus int, out any) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.server.URL+path, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	e.do(t, req, wantStatus, out)
}

func (e *testEnv) do(t *testing.T, req *http.Request, wantStatus int, out any) {
	t.Helper()
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL.Path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: status %d, want %d", req.Method, req.URL.Path, resp.StatusCode, wantStatus)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
}
