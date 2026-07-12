package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/SoWieMarkus/schmubble/internal/config"
	"github.com/SoWieMarkus/schmubble/internal/domain/game"
	"github.com/SoWieMarkus/schmubble/internal/domain/user"
	"github.com/SoWieMarkus/schmubble/internal/platform/auth"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpapi/handler"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpx"
	appmw "github.com/SoWieMarkus/schmubble/internal/transport/middleware"
	transportws "github.com/SoWieMarkus/schmubble/internal/transport/ws"
)

// Deps holds the dependencies required to build the HTTP router. Later
// iterations extend this with more domain services.
type Deps struct {
	Config  *config.Config
	Pool    *pgxpool.Pool
	Logger  *slog.Logger
	Tokens  *auth.TokenManager
	Users   *user.Service
	Games   *game.Service
	WS      *transportws.Handler
	Metrics *metrics.Metrics
}

// NewRouter builds the top-level chi router with the shared middleware stack.
func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(appmw.RequestLogger(deps.Logger))
	if deps.Metrics != nil {
		r.Use(appmw.Metrics(deps.Metrics))
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   deps.Config.HTTP.AllowedOrigins,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", healthz(deps.Pool))

	// Prometheus scrape endpoint.
	if deps.Metrics != nil {
		r.Handle("/metrics", promhttp.HandlerFor(deps.Metrics.Registry(), promhttp.HandlerOpts{}))
	}

	// WebSocket upgrade. Authentication happens inside the handler via a
	// query-parameter access token (browsers can't set handshake headers).
	if deps.WS != nil {
		r.Get("/ws", deps.WS.ServeHTTP)
	}

	// Public auth endpoints. Rate-limited per client IP to blunt brute-force
	// and credential-stuffing attempts.
	authHandler := handler.NewAuthHandler(deps.Users)
	r.Group(func(ar chi.Router) {
		ar.Use(appmw.RateLimit(appmw.KeyByIP, deps.Config.RateLimit.AuthRPS, deps.Config.RateLimit.AuthBurst))
		ar.Mount("/auth", authHandler.Routes())
	})

	// Protected endpoints require a valid access token.
	profileHandler := handler.NewProfileHandler(deps.Users)
	// Move submissions are additionally rate-limited per authenticated user.
	moveLimiter := appmw.RateLimit(appmw.KeyByUser, deps.Config.RateLimit.MoveRPS, deps.Config.RateLimit.MoveBurst)
	gameHandler := handler.NewGameHandler(deps.Games, moveLimiter)
	r.Group(func(pr chi.Router) {
		pr.Use(appmw.Authenticator(deps.Tokens))
		pr.Mount("/profile", profileHandler.Routes())
		pr.Mount("/games", gameHandler.Routes())
	})

	return r
}

// healthz reports service liveness and database connectivity.
func healthz(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			httpx.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
