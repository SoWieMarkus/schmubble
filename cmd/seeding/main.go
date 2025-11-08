package main

import (
	"context"

	authModels "github.com/SoWieMarkus/schmubble/internal/server/domains/authentication/models"
	profileModels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/shared/db/seeders"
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
	); err != nil {
		panic(err)
	}

	seederManager := db.NewSeederManager(
		seeders.NewAdminSeeder(conf.Admin),
	)

	if err := seederManager.Run(ctx, postgres); err != nil {
		panic("Failed to run seeders: " + err.Error())
	}
}
