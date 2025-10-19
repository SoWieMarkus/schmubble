package main

import (
	"context"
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
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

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

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	eventBus := events.NewEventBus()

	userRepository := repositories.NewPostgresUserRepository(postgres)
	friendRepository := repositories.NewPostgresFriendRepository(postgres)
	jwtAuthentication := authentication.NewJWTAuthenticationManager(config.Authentication)

	userService := services.NewUserService(jwtAuthentication, eventBus, userRepository, friendRepository)
	userHandler := handler.NewUserHandler(userService)

	authentication := e.Group("/user")
	{
		authentication.POST("/register", userHandler.Register)
		authentication.POST("/login", userHandler.Login)
		authentication.GET("/profile/:id", userHandler.GetPublicUserProfile)
	}

	if err := e.Start(":8080"); err != nil {
		panic(fmt.Sprintf("failed to start server: %v", err))
	}
}
