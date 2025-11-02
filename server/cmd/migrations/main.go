package main

import (
	"context"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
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
}
