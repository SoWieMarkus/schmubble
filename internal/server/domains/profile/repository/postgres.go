package repository

import (
	"database/sql"
	"errors"

	profileModels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type PostgresRepository struct {
	db *db.Database
}

func NewPostgresRepository(db *db.Database) *PostgresRepository {
	if err := db.CreateTable(
		db.AddTable(profileModels.Profile{}),
	); err != nil {
		panic(err)
	}

	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetProfile(userID int64) (*profileModels.Profile, error) {
	var profile profileModels.Profile
	err := r.db.SelectOne(&profile, "SELECT * FROM "+profileModels.Profile{}.TableName()+" WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *PostgresRepository) GetProfilesByName(displayName string) ([]profileModels.Profile, error) {
	var profiles []profileModels.Profile
	_, err := r.db.Select(&profiles, "SELECT * FROM "+profileModels.Profile{}.TableName()+" WHERE display_name LIKE $1", "%"+displayName+"%")
	if err != nil {
		return nil, err
	}
	return profiles, nil
}
