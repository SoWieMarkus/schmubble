package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/SoWieMarkus/schmubble/internal/config"
	"github.com/SoWieMarkus/schmubble/internal/domain/bot"
	"github.com/SoWieMarkus/schmubble/internal/domain/game"
	"github.com/SoWieMarkus/schmubble/internal/domain/user"
	"github.com/SoWieMarkus/schmubble/internal/platform/auth"
	"github.com/SoWieMarkus/schmubble/internal/platform/database"
	"github.com/SoWieMarkus/schmubble/internal/platform/httpserver"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	appws "github.com/SoWieMarkus/schmubble/internal/platform/ws"
	"github.com/SoWieMarkus/schmubble/internal/storage/migrate"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpapi"
	transportws "github.com/SoWieMarkus/schmubble/internal/transport/ws"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("connected to database")

	if err := migrate.Run(ctx, pool); err != nil {
		return err
	}
	logger.Info("migrations applied")

	tokenManager := auth.NewTokenManager(
		cfg.Auth.JWTSecret,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
	)
	userService := user.NewService(pool, tokenManager)
	gameService := game.NewService(pool)

	// Realtime: in-memory hub + notifier. The game service pushes events after
	// commit; the hub fans them out to connected clients.
	appMetrics := metrics.New()
	hub := appws.NewHub(logger)
	hub.SetConnHooks(appMetrics.WSConnections.Inc, appMetrics.WSConnections.Dec)
	defer hub.CloseAll()
	gameService.SetNotifier(transportws.NewNotifier(hub, logger))
	wsHandler := transportws.NewHandler(hub, tokenManager, logger, cfg.HTTP.AllowedOrigins)

	// Bots: a background worker computes and applies bot moves via the solver.
	// The game service schedules bot turns after each committed move.
	botWorker := bot.NewWorker(gameService, logger, 0)
	gameService.SetBotTrigger(botWorker)
	go botWorker.Run(ctx)
	defer botWorker.Wait()

	router := httpapi.NewRouter(httpapi.Deps{
		Config:  cfg,
		Pool:    pool,
		Logger:  logger,
		Tokens:  tokenManager,
		Users:   userService,
		Games:   gameService,
		WS:      wsHandler,
		Metrics: appMetrics,
	})

	server := httpserver.New(cfg.HTTP, router, logger)
	return server.Run(ctx)
}
