package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/handler"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
	"github.com/SoWieMarkus/schmubble/server/internal/services"
	"github.com/SoWieMarkus/schmubble/server/internal/validator"
	"github.com/SoWieMarkus/schmubble/server/internal/websocket"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"

	"github.com/SoWieMarkus/schmubble/server/internal/middleware"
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
	jwtGenerator := authentication.NewJsonWebTokenGenerator(config.Authentication)
	bcryptHasher := authentication.NewBcryptHasher()

	// Initiailize repositories
	userRepository := repositories.NewPostgresUserRepository(postgres)
	gamesRepository := repositories.NewPostgresGameRepository(postgres)
	bots := repositories.NewPostgresBotRepository(postgres)

	// Initialize services
	userService := services.NewUserService(bcryptHasher, jwtGenerator, eventBus, userRepository)
	gameService := services.NewGameService(eventBus, gamesRepository, userRepository, bots)

	// Initialize echo client
	e := echo.New()
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
	e.Validator = validator.NewBodyValidator()
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	authenticationMiddleware := middleware.RequiresAuthentication(jwtGenerator)

	api := e.Group("/api")
	userHandler := handler.NewUserHandler(userService)
	userHandler.RegisterRoutes(api)

	avatarHandler := handler.NewAvatarHandler(avatars)
	avatarHandler.RegisterRoutes(api)

	gameHandler := handler.NewGameHandler(gameService)
	gameHandler.RegisterRoutes(api, authenticationMiddleware)

	websocketManager := websocket.NewConnectionManager(eventBus)
	websocketHandler := websocket.NewWebSocketHandler(websocketManager, jwtGenerator)
	go websocketManager.Start()
	e.GET("/ws", websocketHandler.HandleConnection)

	if err := eventBus.On(events.GameCreated{}, func(e events.Event) {
		event, ok := e.(events.GameCreated)
		if !ok {
			slog.Error("failed to cast event to GameCreated")
			return
		}

		// Check if all participants have accepted the invitation (e.g. if only bots were invited)
		gameService.ProcessGameStart(event.GameID)
		// TODO: Notify invited players via websocket
	}); err != nil {
		panic("failed to register game created event")
	}

	if err := eventBus.On(events.GameInvitationAnswered{}, func(e events.Event) {
		event, ok := e.(events.GameInvitationAnswered)
		if !ok {
			slog.Error("failed to cast event to GameInvitationAnswered")
			return
		}

		// Check if the game can be started after a participant answered the invitation
		gameService.ProcessGameStart(event.GameID)

		// TODO: Notify the invited players via websocket
	}); err != nil {
		panic("failed to register game invitation answered event")
	}

	if err := eventBus.On(events.UserConnected{}, func(e events.Event) {
		event, ok := e.(events.UserConnected)
		if !ok {
			slog.Error("failed to cast event to UserConnected")
			return
		}

		slog.Info("user connected", "user_id", event.UserID)
		if err := userRepository.UpdateUserOnlineStatus(event.UserID, true); err != nil {
			slog.Error("failed to update user online status", "user_id", event.UserID, "error", err)
		}
	}); err != nil {
		panic("failed to register user connected event")
	}

	if err := eventBus.On(events.UserDisconnected{}, func(e events.Event) {
		event, ok := e.(events.UserDisconnected)
		if !ok {
			slog.Error("failed to cast event to UserDisconnected")
			return
		}

		slog.Info("user disconnected", "user_id", event.UserID)
		if err := userRepository.UpdateUserOnlineStatus(event.UserID, false); err != nil {
			slog.Error("failed to update user online status", "user_id", event.UserID, "error", err)
		}
	}); err != nil {
		panic("failed to register user disconnected event")
	}

	if err := e.Start(":8080"); err != nil {
		panic(fmt.Sprintf("failed to start server: %v", err))
	}
}
