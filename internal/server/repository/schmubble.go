package repository

import "github.com/SoWieMarkus/schmubble/internal/shared/db"

type Schmubble interface{}

type schmubbleRepository struct {
	db *db.Database
}

func NewSchmubbleRepository(db *db.Database) Schmubble {
	return &schmubbleRepository{
		db: db,
	}
}
