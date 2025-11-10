package repository

import (
	"database/sql"
	"errors"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type Profile interface {
	GetProfile(userID int64) (*models.Profile, error)
	GetProfilesByName(displayName string) ([]models.Profile, error)
}

type profileRepository struct {
	db *db.Database
}

func NewProfileRepository(db *db.Database) *profileRepository {
	if err := db.CreateTable(
		db.AddTable(models.Profile{}),
	); err != nil {
		panic(err)
	}

	return &profileRepository{db: db}
}

func (r *profileRepository) GetProfile(userID int64) (*models.Profile, error) {
	var profile models.Profile
	err := r.db.SelectOne(&profile, "SELECT * FROM "+models.Profile{}.TableName()+" WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *profileRepository) GetProfilesByName(displayName string) ([]models.Profile, error) {
	var profiles []models.Profile
	_, err := r.db.Select(&profiles, "SELECT * FROM "+models.Profile{}.TableName()+" WHERE display_name LIKE $1", "%"+displayName+"%")
	if err != nil {
		return nil, err
	}
	return profiles, nil
}
