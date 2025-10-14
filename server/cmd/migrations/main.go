package main

import (
	"context"

	"github.com/SoWieMarkus/schmubble/server/internal/config"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

// List of all tables that are required by the application.
// Note: Removing a table from this list will NOT delete it from the database.
// It will only prevent it from being created if it does not exist.
var tables []db.Table = []db.Table{
	&models.Ban{},
	&models.Bot{},
	&models.Friendship{},
	&models.GameParticipant{},
	&models.Game{},
	&models.Player{},
	&models.Statistics{},
	&models.User{},
}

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

	// Create all necessary tables if they do not exist
	if err := migrater.CreateTableIfNotExists(tables...); err != nil {
		panic("Failed to create tables: " + err.Error())
	}

	// Run migrations
	if err := migrater.Migrate(); err != nil {
		panic("Failed to run migrations: " + err.Error())
	}
}
