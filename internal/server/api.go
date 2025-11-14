package server

import (
	"context"
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/server/domains"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/authentication"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/avatar"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/bot"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/language"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/level"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/profile"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/schmubble"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/skin"
	"github.com/SoWieMarkus/schmubble/internal/server/middleware"
	"github.com/SoWieMarkus/schmubble/internal/server/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/validator"
	"github.com/SoWieMarkus/schmubble/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/shared/events"
	"github.com/SoWieMarkus/schmubble/internal/shared/security"
	"github.com/SoWieMarkus/schmubble/internal/websocket"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

type API struct {
	Config    *config.Config
	Postgres  *db.Database
	EventBus  *events.EventBus
	Echo      *echo.Echo
	JWTGen    *security.JsonWebTokenGenerator
	Handlers  []domains.Handler
	WebSocket *websocket.WebSocketHandler
}

func NewAPI(ctx context.Context) (*API, error) {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize database
	postgres := db.NewPostgresDB(ctx, cfg.Database)

	// Initialize event bus
	eventBus := events.NewEventBus()

	// Initialize security providers
	jwtGenerator := security.NewJsonWebTokenGenerator(cfg.Authentication)
	bcryptHasher := security.NewBcryptHasher()

	// Initialize repositories
	authRepository := repository.NewAuthenticationRepository(postgres)
	gamesRepository := repository.NewSchmubbleRepository(postgres)
	languageRepository := repository.NewLanguageRepository()
	botsRepository := repository.NewBotRepository(postgres)
	avatarsRepository := repository.NewAvatarRepository()
	skinsRepository := repository.NewSkinRepository()
	profileRepository := repository.NewProfileRepository(postgres)
	levelsRepository := repository.NewLevelRepository(postgres)

	// Initialize services
	authService := authentication.NewService(bcryptHasher, jwtGenerator, eventBus, authRepository)
	avatarService := avatar.NewService(avatarsRepository)
	botService := bot.NewService(botsRepository)
	profileService := profile.NewService(profileRepository)
	skinService := skin.NewService(skinsRepository)
	levelService := level.NewService(levelsRepository, languageRepository)
	languageService := language.NewService(languageRepository)
	gameService := schmubble.NewService(eventBus, gamesRepository, authRepository, botsRepository, languageRepository)

	// Initialize Echo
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

	// Initialize handlers
	handlers := []domains.Handler{
		authentication.NewHandler(authService),
		avatar.NewHandler(avatarService),
		bot.NewHandler(botService),
		profile.NewHandler(profileService),
		skin.NewHandler(skinService),
		schmubble.NewHandler(gameService),
		level.NewHandler(levelService),
		language.NewHandler(languageService),
	}

	// Register routes
	api := e.Group("/api")
	for _, handler := range handlers {
		handler.RegisterRoutes(api)
	}

	// Initialize WebSocket
	websocketManager := websocket.NewConnectionManager(eventBus)
	websocketHandler := websocket.NewWebSocketHandler(websocketManager, jwtGenerator)
	go websocketManager.Start()
	e.GET("/ws", websocketHandler.HandleConnection)

	return &API{
		Config:    cfg,
		Postgres:  postgres,
		EventBus:  eventBus,
		Echo:      e,
		JWTGen:    jwtGenerator,
		Handlers:  handlers,
		WebSocket: websocketHandler,
	}, nil
}

func (s *API) Start() error {
	defer s.Postgres.Close()
	return s.Echo.Start(":8080")
}
