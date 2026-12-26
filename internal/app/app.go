// Package app is the composition root: it loads the configuration, wires
// repositories, services and handlers together, builds the router and runs
// the HTTP servers and background jobs until the process is asked to stop.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/SoWieMarkus/gokit/jobs"
	"github.com/SoWieMarkus/gokit/logging"
	"github.com/SoWieMarkus/gokit/oidc"
	"github.com/SoWieMarkus/gokit/server"
	"github.com/SoWieMarkus/gokit/sqlite"

	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/bot"
	"github.com/SoWieMarkus/schmubble/internal/content"
	"github.com/SoWieMarkus/schmubble/internal/daily"
	"github.com/SoWieMarkus/schmubble/internal/friend"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/level"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/progress"
	"github.com/SoWieMarkus/schmubble/internal/push"
	"github.com/SoWieMarkus/schmubble/internal/realtime"
	"github.com/SoWieMarkus/schmubble/internal/skin"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

const shutdownTimeout = 20 * time.Second

// forfeitInterval is how often games past game.TurnTimeout are forfeited.
const forfeitInterval = 10 * time.Minute

// pushInterval is how often the server looks for players to notify.
const pushInterval = 30 * time.Second

// Run starts the application and blocks until it receives SIGINT or SIGTERM.
func Run(version string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if err := logging.Setup(cfg.LogLevel, cfg.LogFormat); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	db, err := sqlite.Open(ctx, cfg.DatabasePath())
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
	// Best moves of replaced level positions are dropped before anything
	// pays out for them.
	kept, dropped, err := c.levels.Prune(ctx)
	if err != nil {
		return fmt.Errorf("prune level scores: %w", err)
	}
	if kept > 0 || dropped > 0 {
		slog.InfoContext(ctx, "pruned level scores of replaced positions", "kept", kept, "dropped", dropped)
	}
	// Medals and games from before XP existed are paid out once.
	n, err := c.levels.Backfill(ctx)
	if err != nil {
		return fmt.Errorf("pay out xp for levels: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "paid out xp for levels", "scores", n)
	}
	n, err = c.games.BackfillXP(ctx)
	if err != nil {
		return fmt.Errorf("pay out xp for games: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "paid out xp for games", "games", n)
	}
	// Daily challenges pay once their day is over.
	n, err = c.daily.PayOut(ctx)
	if err != nil {
		return fmt.Errorf("pay out xp for daily challenges: %w", err)
	}
	if n > 0 {
		slog.InfoContext(ctx, "paid out xp for daily challenges", "days", n)
	}

	apiServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           c.router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	metricsServer := server.MetricsServer(cfg.MetricsAddr, m.Handler())

	if cfg.PasswordRegistrationEnabled {
		slog.Warn("password registration is enabled - anyone who can reach the site can create an account. Set PASSWORD_REGISTRATION_ENABLED=false to only allow accounts from the OpenID Connect provider.")
	}
	if !cfg.SecureCookies() {
		slog.Warn("PUBLIC_URL is not https - session cookies are sent without the Secure flag. Only use this for local development.")
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return server.Serve(apiServer, "api", version) })
	g.Go(func() error { return server.Serve(metricsServer, "metrics", version) })
	g.Go(func() error { return c.bots.Run(ctx) })
	// Bots that were on turn when the server stopped continue now.
	if err := c.games.ResumeBots(ctx); err != nil {
		slog.ErrorContext(ctx, "resume bots", "error", err)
	}
	g.Go(func() error {
		return jobs.Every(ctx, time.Hour, "purge sessions", func(ctx context.Context) error {
			n, err := c.auth.PurgeExpiredSessions(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "purged expired sessions", "count", n)
			}
			return err
		})
	})
	// Daily challenges pay their XP soon after their day ends.
	g.Go(func() error {
		return jobs.Every(ctx, time.Hour, "pay out daily xp", func(ctx context.Context) error {
			n, err := c.daily.PayOut(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "paid out daily xp", "days", n)
			}
			return err
		})
	})
	// Turns time out on a schedule rather than when games are loaded, so
	// the other players get the result and a push without opening the app.
	g.Go(func() error {
		return jobs.Every(ctx, forfeitInterval, "forfeit overdue games", func(ctx context.Context) error {
			n, err := c.games.ForfeitOverdue(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "forfeited overdue games", "count", n)
			}
			return err
		})
	})
	g.Go(func() error {
		return jobs.Every(ctx, pushInterval, "notify players on turn", func(ctx context.Context) error {
			n, err := c.push.NotifyTurns(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "notified players on turn", "count", n)
			}
			return err
		})
	})
	g.Go(func() error {
		return jobs.Every(ctx, pushInterval, "notify invited players", func(ctx context.Context) error {
			n, err := c.push.NotifyInvites(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "notified invited players", "count", n)
			}
			return err
		})
	})
	g.Go(func() error {
		return jobs.Every(ctx, pushInterval, "remind of daily challenge", func(ctx context.Context) error {
			n, err := c.push.RemindDaily(ctx)
			if n > 0 {
				slog.InfoContext(ctx, "reminded of daily challenge", "count", n)
			}
			return err
		})
	})
	g.Go(func() error {
		<-ctx.Done()
		// Websockets are hijacked connections that Shutdown does not close.
		c.hub.CloseAll()
		return server.Shutdown(ctx, shutdownTimeout, apiServer, metricsServer)
	})
	return g.Wait()
}

// components are the wired parts Run needs besides the router.
type components struct {
	router http.Handler
	auth   *auth.Service
	games  *game.Service
	levels *level.Service
	daily  *daily.Service
	bots   *bot.Worker
	hub    *realtime.Hub
	push   *push.Service
}

// build wires repositories, services and handlers. Tests call it with a
// temporary store.
func build(cfg Config, version string, st *store.Store, m *metrics.Metrics) (components, error) {
	authService := auth.NewService(auth.NewRepository(st), m, auth.Config{
		PasswordRegistrationEnabled: cfg.PasswordRegistrationEnabled,
		PasswordLoginEnabled:        cfg.PasswordLoginEnabled,
		SessionTTL:                  cfg.SessionTTL,
	})
	progressService := progress.NewService(progress.NewRepository(st))
	userService := user.NewService(user.NewRepository(st), progressService.UnlockedAvatars)
	friendService := friend.NewService(friend.NewRepository(st), m)
	gameService := game.NewService(st, friendService, m)
	botWorker := bot.NewWorker(gameService, m, bot.Options{
		Workers:  cfg.BotWorkers,
		MinDelay: cfg.BotMinDelay,
		MaxDelay: cfg.BotMaxDelay,
	})
	hub := realtime.NewHub(friendService, gameService, userService, m)

	friendService.SetRealtime(hub, hub)
	gameService.SetNotifier(hub)
	gameService.SetPresence(hub)
	gameService.SetEmoter(hub)
	gameService.SetBotScheduler(botWorker)
	authService.SetBeforeDelete(gameService.LeaveAll)

	levelService := level.NewService(level.NewRepository(st))
	dailySource := daily.NewDirSource(cfg.DailyDir)
	dailySource.Check()
	dailyService := daily.NewService(daily.NewRepository(st), dailySource)
	userService.SetStreak(dailyService.Streaks)

	vapid, err := push.LoadVAPIDKeys(cfg.DataDir)
	if err != nil {
		return components{}, err
	}
	senders := map[push.Kind]push.Sender{push.KindWeb: push.NewWeb(vapid, cfg.PublicURL.Host)}
	if cfg.FCMCredentialsFile != "" {
		fcm, err := push.NewFCM(cfg.FCMCredentialsFile)
		if err != nil {
			return components{}, err
		}
		senders[push.KindFCM] = fcm
	}
	pushService := push.NewService(st, senders, gameService, dailyService, hub, m)

	contentHandler, err := content.NewHandler()
	if err != nil {
		return components{}, fmt.Errorf("content manifest: %w", err)
	}

	router, err := newRouter(routerConfig{
		version:           version,
		publicOrigin:      cfg.PublicOrigin(),
		trustProxyHeaders: cfg.TrustProxyHeaders,
	}, st.DB(), m, handlers{
		auth:     auth.NewHandler(authService, authHandlerConfig(cfg)),
		user:     user.NewHandler(userService),
		friend:   friend.NewHandler(friendService),
		game:     game.NewHandler(gameService),
		level:    level.NewHandler(levelService),
		daily:    daily.NewHandler(dailyService),
		skin:     skin.NewHandler(skin.NewService(skin.NewRepository(st), skin.Combine(progressService.UnlockedSkins, dailyService.RewardSkins))),
		progress: progress.NewHandler(progressService),
		meta:     meta.NewHandler(),
		content:  contentHandler,
		realtime: realtime.NewHandler(hub, cfg.PublicURL.Host),
		push:     push.NewHandler(pushService, vapid.Public),
	})
	if err != nil {
		return components{}, err
	}
	return components{router: router, auth: authService, games: gameService, levels: levelService, daily: dailyService, bots: botWorker, hub: hub, push: pushService}, nil
}

func authHandlerConfig(cfg Config) auth.HandlerConfig {
	out := auth.HandlerConfig{
		SecureCookies:  cfg.SecureCookies(),
		LoginRateLimit: cfg.LoginRateLimit,
	}
	if cfg.OIDCIssuer != "" {
		out.SSOName = cfg.OIDCName
		out.SSO = oidc.New(oidc.Config{
			Issuer:        cfg.OIDCIssuer,
			ClientID:      cfg.OIDCClientID,
			ClientSecret:  cfg.OIDCClientSecret,
			RedirectURL:   cfg.PublicOrigin() + "/api/v1" + auth.SSOCallbackPath,
			CookieName:    "schmubble_sso",
			SecureCookies: cfg.SecureCookies(),
		})
	}
	return out
}
