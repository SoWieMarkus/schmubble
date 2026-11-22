package app

// This file assembles the HTTP API: global middleware, health checks, the
// OpenAPI docs and the routes of every feature package.

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	// Registers the generated OpenAPI spec with swag.
	_ "github.com/SoWieMarkus/schmubble/api/openapi"
	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/content"
	"github.com/SoWieMarkus/schmubble/internal/friend"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/level"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/httpx"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/realtime"
	"github.com/SoWieMarkus/schmubble/internal/skin"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

type pinger interface {
	Ping(ctx context.Context) error
}

// handlers are the HTTP handlers of all feature packages.
type handlers struct {
	auth     *auth.Handler
	user     *user.Handler
	friend   *friend.Handler
	game     *game.Handler
	level    *level.Handler
	skin     *skin.Handler
	meta     *meta.Handler
	content  *content.Handler
	realtime *realtime.Handler
}

type routerConfig struct {
	version           string
	publicOrigin      string
	trustProxyHeaders bool
}

// newRouter builds the router for the whole API.
func newRouter(cfg routerConfig, db pinger, m *metrics.Metrics, h handlers) (http.Handler, error) {
	csrf, err := crossOriginProtection(cfg.publicOrigin)
	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	if cfg.trustProxyHeaders {
		r.Use(realIPFromProxy)
	}
	r.Use(
		requestLogger,
		middleware.Recoverer,
		m.Middleware,
		securityHeaders,
	)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteProblem(w, r, http.StatusNotFound, "route_not_found", "this route does not exist", nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteProblem(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed on this route", nil)
	})

	r.Get("/healthz", health(cfg.version))
	r.Get("/readyz", ready(cfg.version, db))
	r.Group(func(r chi.Router) {
		// The swagger UI needs scripts and styles, relax the API policy.
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Del("Content-Security-Policy")
				next.ServeHTTP(w, req)
			})
		})
		r.Get("/api/docs/*", httpSwagger.Handler(httpSwagger.URL("/api/docs/doc.json")))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(csrf)
		// The websocket stays open for hours, it must not get a timeout.
		r.With(h.auth.RequireUser).Get("/ws", h.realtime.ServeHTTP)

		// Plain request/response routes get a timeout.
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(15 * time.Second))
			h.auth.Mount(r)
			h.meta.Mount(r)
			h.content.Mount(r)

			r.Group(func(r chi.Router) {
				r.Use(h.auth.RequireUser)
				h.auth.MountProtected(r)
				h.user.Mount(r)
				h.friend.Mount(r)
				h.game.Mount(r)
				h.level.Mount(r)
				h.skin.Mount(r)
			})
		})
	})
	return r, nil
}
