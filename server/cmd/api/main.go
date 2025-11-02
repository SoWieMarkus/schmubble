package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/authentication"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/avatar"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble"
	"github.com/SoWieMarkus/schmubble/server/internal/echo/middleware"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/events"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/security"
	"github.com/SoWieMarkus/schmubble/server/internal/websocket"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"

	authRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/repository"
	botRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/bot/repository"
	schmubbleRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble/repository"
	"github.com/SoWieMarkus/schmubble/server/internal/echo/validator"
)

//go:embed assets/avatars/default.jpg
var defaultAvatar []byte

//go:embed assets/avatars/chester.jpg
var chesterAvatar []byte

var avatars = map[string][]byte{
	"default": defaultAvatar,
	"chester": chesterAvatar,
}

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
	languageRepository := dictionary.NewInMemoryLanguageRepository()
	botsRepository := botRepository.NewPostgresRepository(postgres)

	// Initialize services
	authService := authentication.NewService(
		bcryptHasher,
		jwtGenerator,
		eventBus,
		authRepository,
	)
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

	avatarHandler := avatar.NewHandler(avatars)
	avatarHandler.RegisterRoutes(api)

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
