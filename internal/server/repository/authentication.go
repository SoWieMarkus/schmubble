package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
)

type Authentication interface {
	// Get a user by their ID
	GetUserById(userID int64) (*models.User, error)
	// Get a user by their username
	GetUserByUsername(username string) (*models.User, error)
	// Create a new user along with their profile in a transaction
	CreateUser(user *models.User, profile *models.Profile) error
}

type authenticationRepository struct {
	db *db.Database
}

func NewAuthenticationRepository(db *db.Database) Authentication {
	if err := db.CreateTable(
		db.AddTable(models.User{}),
		db.AddTable(models.Profile{}),
	); err != nil {
		panic(err)
	}

	return &authenticationRepository{db: db}
}

// --- Implementation of Repository interface ---

func (r *authenticationRepository) GetUserById(userID int64) (*models.User, error) {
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

func (r *authenticationRepository) GetUserByUsername(username string) (*models.User, error) {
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

func (r *authenticationRepository) CreateUser(user *models.User, profile *models.Profile) error {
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
