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

	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/bot"
	"github.com/SoWieMarkus/schmubble/internal/content"
	"github.com/SoWieMarkus/schmubble/internal/friend"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/level"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/realtime"
	"github.com/SoWieMarkus/schmubble/internal/skin"
	"github.com/SoWieMarkus/schmubble/internal/user"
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
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("close database", "error", err)
		}
	}()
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
	g.Go(func() error { return c.bots.Run(ctx) })
	// Bots that were on turn when the server stopped continue now.
	if err := c.games.ResumeBots(ctx); err != nil {
		slog.ErrorContext(ctx, "resume bots", "error", err)
	}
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
		// Websockets are hijacked connections that Shutdown does not close.
		c.hub.CloseAll()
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
	games  *game.Service
	bots   *bot.Worker
	hub    *realtime.Hub
}

// build wires repositories, services and handlers. Tests call it with a
// temporary store.
func build(cfg Config, version string, st *store.Store, m *metrics.Metrics) (components, error) {
	authService := auth.NewService(auth.NewRepository(st), m, auth.Config{
		RegistrationEnabled: cfg.RegistrationEnabled,
		SessionTTL:          cfg.SessionTTL,
	})
	userService := user.NewService(user.NewRepository(st))
	friendService := friend.NewService(friend.NewRepository(st), m)
	gameService := game.NewService(st, friendService, m)
	botWorker := bot.NewWorker(gameService, m, bot.Options{
		Workers:  cfg.BotWorkers,
		MinDelay: cfg.BotMinDelay,
		MaxDelay: cfg.BotMaxDelay,
	})
	hub := realtime.NewHub(friendService, userService, m)

	friendService.SetRealtime(hub, hub)
	gameService.SetNotifier(hub)
	gameService.SetBotScheduler(botWorker)
	authService.SetBeforeDelete(gameService.LeaveAll)

	contentHandler, err := content.NewHandler()
	if err != nil {
		return components{}, fmt.Errorf("content manifest: %w", err)
	}

	router, err := newRouter(routerConfig{
		version:           version,
		publicOrigin:      cfg.PublicOrigin(),
		trustProxyHeaders: cfg.TrustProxyHeaders,
	}, st, m, handlers{
		auth: auth.NewHandler(authService, auth.HandlerConfig{
			SecureCookies:  cfg.SecureCookies(),
			LoginRateLimit: cfg.LoginRateLimit,
		}),
		user:     user.NewHandler(userService),
		friend:   friend.NewHandler(friendService),
		game:     game.NewHandler(gameService),
		level:    level.NewHandler(level.NewService(level.NewRepository(st))),
		skin:     skin.NewHandler(skin.NewService(skin.NewRepository(st))),
		meta:     meta.NewHandler(),
		content:  contentHandler,
		realtime: realtime.NewHandler(hub, cfg.PublicURL.Host),
	})
	if err != nil {
		return components{}, err
	}
	return components{router: router, auth: authService, games: gameService, bots: botWorker, hub: hub}, nil
}
