package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/internal/server/domains/authentication"
	authRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/authentication/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/avatar"
	avatarRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/avatar/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/bot"
	botRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/repository"
	languageRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/language/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/profile"
	profileRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/schmubble"
	schmubbleRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/schmubble/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/skin"
	skinRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/skin/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/middleware"
	"github.com/SoWieMarkus/schmubble/internal/server/validator"
	"github.com/SoWieMarkus/schmubble/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/shared/events"
	"github.com/SoWieMarkus/schmubble/internal/shared/security"
	"github.com/SoWieMarkus/schmubble/internal/websocket"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	config, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load database configuration: " + err.Error())
	}

	ctx := context.Background()

	// Initialize database connection
	postgres := db.NewPostgresDB(ctx, config.Database)
	defer postgres.Close()

	slog.Info("Connected to Postgres database")

	// Initialize event bus
	eventBus := events.NewEventBus()

	// Initialize authentications providers
	jwtGenerator := security.NewJsonWebTokenGenerator(config.Authentication)
	bcryptHasher := security.NewBcryptHasher()

	// Initiailize repositories
	authRepository := authRepository.NewPostgresRepository(postgres)
	gamesRepository := schmubbleRepository.NewPostgresRepository(postgres)
	languageRepository := languageRepository.NewEmbedRepository()
	botsRepository := botRepository.NewPostgresRepository(postgres)
	avatarsRepository := avatarRepository.NewEmbedRepository()
	skinsRepository := skinRepository.NewEmbedRepository()
	profileRepository := profileRepository.NewPostgresRepository(postgres)

	// Initialize services
	authService := authentication.NewService(
		bcryptHasher,
		jwtGenerator,
		eventBus,
		authRepository,
	)
	avatarService := avatar.NewService(avatarsRepository)
	botService := bot.NewService(botsRepository)
	profileService := profile.NewService(profileRepository)
	skinService := skin.NewService(skinsRepository)
	gameService := schmubble.NewService(
		eventBus,
		gamesRepository,
		authRepository,
		botsRepository,
		languageRepository,
	)

	// Initialize echo client
	e := echo.New()
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
	e.Validator = validator.NewBodyValidator()
	e.Use(middleware.Logging)
	e.Use(middleware.RequiresAuthentication(jwtGenerator))
	e.Use(echoMiddleware.Recover())
	e.Use(middleware.Errors)

	api := e.Group("/api")
	authHandler := authentication.NewHandler(authService)
	authHandler.RegisterRoutes(api)

	avatarHandler := avatar.NewHandler(avatarService)
	avatarHandler.RegisterRoutes(api)

	botHandler := bot.NewHandler(botService)
	botHandler.RegisterRoutes(api)

	profileHandler := profile.NewHandler(profileService)
	profileHandler.RegisterRoutes(api)

	skinHandler := skin.NewHandler(skinService)
	skinHandler.RegisterRoutes(api)

	gameHandler := schmubble.NewHandler(gameService)
	gameHandler.RegisterRoutes(api)

	websocketManager := websocket.NewConnectionManager(eventBus)
	websocketHandler := websocket.NewWebSocketHandler(websocketManager, jwtGenerator)
	go websocketManager.Start()
	e.GET("/ws", websocketHandler.HandleConnection)

	if err := e.Start(":8080"); err != nil {
		panic(fmt.Sprintf("failed to start server: %v", err))
	}
}
