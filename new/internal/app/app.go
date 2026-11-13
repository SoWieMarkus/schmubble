// Package app is the composition root: it loads the configuration, wires
// repositories, services and handlers together, builds the router and runs
// the HTTP servers and background jobs until the process is asked to stop.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/SoWieMarkus/schmubble/new/internal/auth"
	"github.com/SoWieMarkus/schmubble/new/internal/friend"
	"github.com/SoWieMarkus/schmubble/new/internal/meta"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/new/internal/user"
)

const shutdownTimeout = 20 * time.Second

// Run starts the application and blocks until it receives SIGINT or SIGTERM.
func Run(version string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	setupLogger(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	db, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	defer db.Close()
	if err := store.Migrate(ctx, db); err != nil {
		return err
	}
	st := store.NewStore(db)
	m := metrics.New(version, db)
	c, err := build(cfg, version, st, m)
	if err != nil {
		return err
	}

	apiServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           c.router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	metricsMux := http.NewServeMux()
	metricsMux.Handle("GET /metrics", m.Handler())
	metricsServer := &http.Server{
		Addr:              cfg.MetricsAddr,
		Handler:           metricsMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if !cfg.SecureCookies() {
		slog.Warn("PUBLIC_URL is not https - session cookies are sent without the Secure flag. Only use this for local development.")
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return serve(apiServer, "api", version) })
	g.Go(func() error { return serve(metricsServer, "metrics", version) })
	g.Go(func() error {
		return every(ctx, time.Hour, "purge sessions", func(ctx context.Context) error {
			n, err := c.auth.PurgeExpiredSessions(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "purged expired sessions", "count", n)
			}
			return err
		})
	})
	g.Go(func() error {
		<-ctx.Done()
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		return errors.Join(apiServer.Shutdown(shutdownCtx), metricsServer.Shutdown(shutdownCtx))
	})
	return g.Wait()
}

func serve(srv *http.Server, name, version string) error {
	slog.Info("listening", "server", name, "addr", srv.Addr, "version", version)
	err := srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("%s server: %w", name, err)
}

// every runs job once right away and then at every interval until ctx ends.
// Job errors are logged, they never stop the server.
func every(ctx context.Context, interval time.Duration, name string, job func(context.Context) error) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := job(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "background job failed", "job", name, "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func setupLogger(cfg Config) {
	opts := &slog.HandlerOptions{Level: cfg.LogLevel}
	var handler slog.Handler = slog.NewJSONHandler(os.Stdout, opts)
	if cfg.LogFormat == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(handler))
}

// components are the wired parts Run needs besides the router.
type components struct {
	router http.Handler
	auth   *auth.Service
}

// build wires repositories, services and handlers. Tests call it with a
// temporary store.
func build(cfg Config, version string, st *store.Store, m *metrics.Metrics) (components, error) {
	authService := auth.NewService(auth.NewRepository(st), m, auth.Config{
		RegistrationEnabled: cfg.RegistrationEnabled,
		SessionTTL:          cfg.SessionTTL,
	})
	friendService := friend.NewService(friend.NewRepository(st), m)

	router, err := newRouter(routerConfig{
		version:           version,
		publicOrigin:      cfg.PublicOrigin(),
		trustProxyHeaders: cfg.TrustProxyHeaders,
	}, st, m, handlers{
		auth: auth.NewHandler(authService, auth.HandlerConfig{
			SecureCookies:  cfg.SecureCookies(),
			LoginRateLimit: cfg.LoginRateLimit,
		}),
		user:   user.NewHandler(user.NewService(user.NewRepository(st))),
		friend: friend.NewHandler(friendService),
		meta:   meta.NewHandler(),
	})
	if err != nil {
		return components{}, err
	}
	return components{router: router, auth: authService}, nil
}
