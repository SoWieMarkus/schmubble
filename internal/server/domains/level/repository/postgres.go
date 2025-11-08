package repository

import (
	"github.com/SoWieMarkus/schmubble/internal/server/domains/level/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type PostgresResultRepository struct {
	db *db.Database
}

func NewResultDBRepository(db *db.Database) *PostgresResultRepository {
	// Ensure the level specific tables exist
	if err := db.CreateTable(
		db.AddTable(models.Statistics{}),
		db.AddTable(models.Result{}),
	); err != nil {
		panic(err)
	}

	return &PostgresResultRepository{
		db: db,
	}
}

// --- Implementation of Repository interface ---
