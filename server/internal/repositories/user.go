package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type UserRepository interface {
	// Get a user by their ID
	GetUserById(userID int64) (*models.User, error)
	// Get a user by their username
	GetUserByUsername(username string) (*models.User, error)
	// Create a new user along with their profile in a transaction
	CreateUser(user *models.User, profile *models.UserProfile) error
	// Update the online status of a user
	UpdateUserOnlineStatus(userID int64, online bool) error
	// Get the profile of a user by their user ID
	GetUserProfileByUserID(userID int64) (*models.UserProfile, error)
	GetUserProfilesByUserIDs(userIDs []int64) (map[int64]*models.UserProfile, error)
}

type PostgresUserRepository struct {
	db *db.Database
}

func NewPostgresUserRepository(db *db.Database) *PostgresUserRepository {
	if err := db.CreateTable(
		db.AddTable(models.User{}),
		db.AddTable(models.UserProfile{}),
	); err != nil {
		panic(err)
	}

	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) GetUserById(userID int64) (*models.User, error) {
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

func (r *PostgresUserRepository) GetUserByUsername(username string) (*models.User, error) {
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

func (r *PostgresUserRepository) CreateUser(user *models.User, profile *models.UserProfile) error {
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

func (r *PostgresUserRepository) UpdateUserOnlineStatus(userID int64, online bool) error {
	tableName := models.UserProfile{}.TableName()
	if _, err := r.db.Exec("UPDATE "+tableName+" SET online = $1 WHERE user_id = $2", online, userID); err != nil {
		return err
	}
	return nil
}

func (r *PostgresUserRepository) GetUserProfileByUserID(userID int64) (*models.UserProfile, error) {
	var profile models.UserProfile
	tableName := models.UserProfile{}.TableName()
	err := r.db.SelectOne(&profile, "SELECT * FROM "+tableName+" WHERE user_id = $1", userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *PostgresUserRepository) GetUserProfilesByUserIDs(userIDs []int64) (map[int64]*models.UserProfile, error) {
	if len(userIDs) == 0 {
		return make(map[int64]*models.UserProfile), nil
	}

	var profiles []models.UserProfile
	tableName := models.UserProfile{}.TableName()

	// Dynamically build the query with placeholders
	placeholders := make([]string, len(userIDs))
	args := make([]interface{}, len(userIDs))
	for i, id := range userIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1) // Create placeholders like $1, $2, $3, ...
		args[i] = id                              // Add the userID to the arguments
	}

	query := fmt.Sprintf("SELECT * FROM %s WHERE user_id IN (%s)", tableName, strings.Join(placeholders, ","))
	if _, err := r.db.Select(&profiles, query, args...); err != nil {
		return nil, err
	}

	// Map the profiles by user ID
	profileMap := make(map[int64]*models.UserProfile)
	for _, profile := range profiles {
		profileMap[profile.UserID] = &profile
	}
	return profileMap, nil
}
