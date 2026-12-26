package app

// This file assembles the HTTP API: global middleware, health checks, the
// OpenAPI docs and the routes of every feature package.

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/SoWieMarkus/gokit/httpx"
	"github.com/SoWieMarkus/gokit/server"

	// Registers the generated OpenAPI spec with swag.
	_ "github.com/SoWieMarkus/schmubble/api/openapi"
	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/content"
	"github.com/SoWieMarkus/schmubble/internal/daily"
	"github.com/SoWieMarkus/schmubble/internal/friend"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/level"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/progress"
	"github.com/SoWieMarkus/schmubble/internal/push"
	"github.com/SoWieMarkus/schmubble/internal/realtime"
	"github.com/SoWieMarkus/schmubble/internal/skin"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

// handlers are the HTTP handlers of all feature packages.
type handlers struct {
	auth     *auth.Handler
	user     *user.Handler
	friend   *friend.Handler
	game     *game.Handler
	level    *level.Handler
	daily    *daily.Handler
	skin     *skin.Handler
	progress *progress.Handler
	meta     *meta.Handler
	content  *content.Handler
	realtime *realtime.Handler
	push     *push.Handler
}

type routerConfig struct {
	version           string
	publicOrigin      string
	trustProxyHeaders bool
}

// newRouter builds the router for the whole API.
func newRouter(cfg routerConfig, db server.Pinger, m *metrics.Metrics, h handlers) (http.Handler, error) {
	csrf, err := server.CrossOriginProtection(cfg.publicOrigin)
	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	if cfg.trustProxyHeaders {
		r.Use(server.RealIPFromProxy)
	}
	r.Use(
		server.RequestLogger,
		middleware.Recoverer,
		m.Middleware,
		server.SecurityHeaders,
	)
	r.NotFound(httpx.NotFound)
	r.MethodNotAllowed(httpx.MethodNotAllowed)

	r.Get(server.HealthPath, server.Health(cfg.version))
	r.Get(server.ReadyPath, server.Ready(cfg.version, db))
	r.Group(func(r chi.Router) {
		// The swagger UI needs scripts and styles, relax the API policy.
		r.Use(server.AllowScripts)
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
				h.daily.Mount(r)
				h.skin.Mount(r)
				h.progress.Mount(r)
				h.push.Mount(r)
			})
		})
	})
	return r, nil
}
