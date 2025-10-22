package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/handler"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
	"github.com/SoWieMarkus/schmubble/server/internal/services"
	"github.com/SoWieMarkus/schmubble/server/internal/websocket"
	"github.com/go-playground/validator/v10"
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

type BodyValidator struct {
	validator *validator.Validate
}

func NewBodyValidator() *BodyValidator {
	v := validator.New()
	err := v.RegisterValidation("password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()

		// Check minimum length
		if len(password) < 8 {
			return false
		}

		// Check for at least one lowercase letter
		if hasLower, err := regexp.MatchString(`[a-z]`, password); !hasLower || err != nil {
			return false
		}

		// Check for at least one uppercase letter
		if hasUpper, err := regexp.MatchString(`[A-Z]`, password); !hasUpper || err != nil {
			return false
		}

		// Check for at least one digit
		if hasDigit, err := regexp.MatchString(`\d`, password); !hasDigit || err != nil {
			return false
		}

		// Check for at least one special character
		if hasSpecial, err := regexp.MatchString(`[@$!%*?&#\.,]`, password); !hasSpecial || err != nil {
			return false
		}

		// Check that password only contains allowed characters
		if validChars, err := regexp.MatchString(`^[A-Za-z\d@$!%*?&#\.,]+$`, password); !validChars || err != nil {
			return false
		}
		return true
	})
	if err != nil {
		panic(err)
	}
	return &BodyValidator{
		validator: v,
	}
}

func (bv *BodyValidator) Validate(i any) error {
	if err := bv.validator.Struct(i); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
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

	e := echo.New()

	e.Validator = NewBodyValidator()

	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())

	eventBus := events.NewEventBus()

	userRepository := repositories.NewPostgresUserRepository(postgres)
	gamesRepository := repositories.NewPostgresGameRepository(postgres)
	bots := repositories.NewPostgresBotRepository(postgres)

	jwtGenerator := authentication.NewJsonWebTokenGenerator(config.Authentication)
	bcryptHasher := authentication.NewBcryptHasher()

	authenticationMiddleware := middleware.RequiresAuthentication(jwtGenerator)

	userService := services.NewUserService(bcryptHasher, jwtGenerator, eventBus, userRepository)
	gameService := services.NewGameService(eventBus, gamesRepository, userRepository, bots)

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
	}); err != nil {
		panic("failed to register user connected event")
	}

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

	if err := e.Start(":8080"); err != nil {
		panic(fmt.Sprintf("failed to start server: %v", err))
	}
}
