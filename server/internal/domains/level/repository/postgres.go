package repository

import (
	"github.com/SoWieMarkus/schmubble/server/internal/domains/level/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
)

type PostgresRepository struct {
	db *db.Database
}

func NewPostgresRepository(db *db.Database) *PostgresRepository {
	// Ensure the level specific tables exist
	if err := db.CreateTable(
		db.AddTable(models.Level{}),
		db.AddTable(models.Statistics{}),
		db.AddTable(models.Result{}),
	); err != nil {
		panic(err)
	}

	return &PostgresRepository{
		db: db,
	}
}

// --- Implementation of Repository interface ---
