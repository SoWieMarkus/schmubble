package repositories

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type UserRepository interface {
	// Get a user by their ID
	GetUserById(userID int64) *models.User
	// Get a user by their username address
	GetUserByUsername(username string) *models.User
	// Get user profile along with statistics by user ID
	GetUserProfileWithStatistics(userID int64) *models.UserProfileWithStatistics
	// Create a new user along with their profile and statistics in a transaction
	CreateUser(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error
	// Check if a username already exists
	UsernameExists(username string) bool
	// Check if a user with the given ID exists
	UserWithIdExists(userID int64) bool
	// Update the online status of a user
	UpdateUserOnlineStatus(userID int64, online bool) error
}

type PostgresUserRepository struct {
	db *db.Database
}

func NewPostgresUserRepository(db *db.Database) *PostgresUserRepository {
	if err := db.CreateTable(
		db.AddTable(models.User{}),
		db.AddTable(models.UserProfile{}),
		db.AddTable(models.UserStatistics{}),
	); err != nil {
		panic(err)
	}

	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) GetUserById(userID int64) *models.User {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE id = $1", userID)
	if err != nil {
		slog.Error("failed to get user by id", "error", err)
		return nil
	}
	return &user
}

func (r *PostgresUserRepository) GetUserByUsername(username string) *models.User {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE username = $1", username)
	if err != nil {
		slog.Error("failed to get user by username", "error", err)
		return nil
	}
	return &user
}

func (r *PostgresUserRepository) CreateUser(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error {
	// Validate input values to avoid panic of db.Insert()
	if user == nil {
		return fmt.Errorf("passed nil pointer as user")
	}
	if profile == nil {
		return fmt.Errorf("passed nil pointer as profile")
	}
	if statistics == nil {
		return fmt.Errorf("passed nil pointer as statistics")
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
	statistics.UserID = user.ID
	if err := transaction.Insert(profile, statistics); err != nil {
		return err
	}
	return transaction.Commit()
}

func (r *PostgresUserRepository) GetUserProfileWithStatistics(userID int64) *models.UserProfileWithStatistics {
	var profile models.UserProfileWithStatistics
	profilesTable := models.UserProfile{}.TableName()
	statisticTable := models.UserStatistics{}.TableName()

	err := r.db.SelectOne(&profile, "SELECT * FROM "+profilesTable+" p JOIN "+statisticTable+" s ON p.user_id = s.user_id WHERE p.user_id = $1", userID)
	if err != nil {
		slog.Error("failed to get user profile with statistics", "error", err)
		return nil
	}
	return &profile
}

func (r *PostgresUserRepository) UsernameExists(username string) bool {
	var count int
	tableName := models.User{}.TableName()
	if err := r.db.SelectOne(&count, "SELECT COUNT(*) FROM "+tableName+" WHERE username = $1", username); err != nil {
		slog.Error("failed to check if username exists", "error", err)
		return false
	}
	return count > 0
}

func (r *PostgresUserRepository) UserWithIdExists(userID int64) bool {
	var count int
	tableName := models.User{}.TableName()
	if err := r.db.SelectOne(&count, "SELECT COUNT(*) FROM "+tableName+" WHERE id = $1", userID); err != nil {
		slog.Error("failed to check if user with id exists", "error", err)
		return false
	}
	return count > 0
}

func (r *PostgresUserRepository) UpdateUserOnlineStatus(userID int64, online bool) error {
	tableName := models.UserProfile{}.TableName()
	if _, err := r.db.Exec("UPDATE "+tableName+" SET online = $1 WHERE user_id = $2", online, userID); err != nil {
		slog.Error("failed to update user online status", "error", err)
		return err
	}
	return nil
}
