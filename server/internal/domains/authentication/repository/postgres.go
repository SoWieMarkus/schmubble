package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/models"
	profile "github.com/SoWieMarkus/schmubble/server/internal/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
)

type PostgresRepository struct {
	db *db.Database
}

func NewPostgresRepository(db *db.Database) *PostgresRepository {
	if err := db.CreateTable(
		db.AddTable(models.User{}),
		db.AddTable(profile.Profile{}),
	); err != nil {
		panic(err)
	}

	return &PostgresRepository{db: db}
}

// --- Implementation of AuthenticationRepository interface ---

func (r *PostgresRepository) GetUserById(userID int64) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresRepository) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE username = $1", username)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresRepository) CreateUser(user *models.User, profile *profile.Profile) error {
	// Validate input values to avoid panic of db.Insert()
	if user == nil {
		return fmt.Errorf("passed nil pointer as user")
	}
	if profile == nil {
		return fmt.Errorf("passed nil pointer as profile")
	}

	transaction, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err := transaction.Rollback(); err != nil && err != sql.ErrTxDone {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()
	now := time.Now()
	user.CreatedAt = now
	profile.CreatedAt = now

	if err := transaction.Insert(user); err != nil {
		return err
	}
	profile.UserID = user.ID
	if err := transaction.Insert(profile); err != nil {
		return err
	}
	return transaction.Commit()
}
