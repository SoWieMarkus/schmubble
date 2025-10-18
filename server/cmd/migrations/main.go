package main

import (
	"context"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
	"github.com/SoWieMarkus/schmubble/server/internal/services"
)

func main() {
	config, err := config.LoadDatabaseConfig()
	if err != nil {
		panic("Failed to load database configuration: " + err.Error())
	}

	ctx := context.Background()

	// Initialize database connection
	postgres := db.NewPostgresDB(ctx, config)
	defer postgres.Close()

	// Initialize new migrater
	migrater := db.NewMigrater(postgres)

	// Run migrations
	if err := migrater.Migrate(); err != nil {
		panic("Failed to run migrations: " + err.Error())
	}

	userRepository := repositories.NewPostgresUserRepository(postgres)
	playerRepository := repositories.NewPostgresPlayerRepository(postgres)
	statisticsRepository := repositories.NewPostgresStatisticsRepository(postgres)
	botRepository := repositories.NewPostgresBotRepository(postgres)
	friendshipRepository := repositories.NewPostgresFriendshipRepository(postgres)
	gameRepository := repositories.NewPostgresGameRepository(postgres)
	gameParticipantRepository := repositories.NewPostgresGameParticipantRepository(postgres)

	userService := services.NewUserService(userRepository, playerRepository, statisticsRepository)
	friendshipService := services.NewFriendshipService(playerRepository, friendshipRepository)
	gameService := services.NewGameService(playerRepository, gameRepository, gameParticipantRepository, botRepository)

	slog.Info("initialized services", "user", userService, "friendship", friendshipService, "game", gameService)

}
