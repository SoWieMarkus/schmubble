package main

import (
	"context"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	authModels "github.com/SoWieMarkus/schmubble/internal/server/domains/authentication/models"
	botModels "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
	profileModels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/internal/server/seeders"
	"github.com/SoWieMarkus/schmubble/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load database configuration: " + err.Error())
	}

	ctx := context.Background()

	// Initialize database connection
	postgres := db.NewPostgresDB(ctx, conf.Database)
	defer postgres.Close()

	if err := postgres.CreateTable(
		postgres.AddTable(authModels.User{}),
		postgres.AddTable(profileModels.Profile{}),
		postgres.AddTable(botModels.Bot{}),
	); err != nil {
		panic(err)
	}

	botData, err := bots.GetAllBots()
	if err != nil {
		panic("Failed to get all bots: " + err.Error())
	}

	seederManager := db.NewSeederManager(
		seeders.NewAdminSeeder(conf.Admin),
		seeders.NewBotSeeder(botData),
	)

	if err := seederManager.Run(ctx, postgres); err != nil {
		panic("Failed to run seeders: " + err.Error())
	}
}
