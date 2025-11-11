package main

import (
	"context"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/internal/server/models"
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
		postgres.AddTable(models.User{}),
		postgres.AddTable(models.Profile{}),
		postgres.AddTable(models.Bot{}),
		postgres.AddTable(models.Level{}),
	); err != nil {
		panic(err)
	}

	botData, err := bots.GetAllBots()
	if err != nil {
		panic("Failed to get all bots: " + err.Error())
	}

	levelData, err := levels.GetAllLevels()
	if err != nil {
		panic("Failed to get all levels: " + err.Error())
	}

	seederManager := db.NewSeederManager(
		seeders.NewAdminSeeder(conf.Admin),
		seeders.NewBotSeeder(botData),
		seeders.NewLevelSeeder(levelData),
	)

	if err := seederManager.Run(ctx, postgres); err != nil {
		panic("Failed to run seeders: " + err.Error())
	}
}
