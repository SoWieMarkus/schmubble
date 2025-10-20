package repositories

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type UserRepository interface {
	// Get a user by their ID
	GetUserById(userId int64) (*models.User, error)
	// Get a user by their username address
	GetUserByUsername(username string) (*models.User, error)
	// Get profile for a user by their user ID
	GetProfileByUserId(userId int64) (*models.UserProfile, error)
	// Get statistics for a user by their user ID
	GetStatisticsByUserId(userId int64) (*models.UserStatistics, error)
	// Get user profile along with statistics by user ID
	GetUserProfileWithStatistics(userId int64) (*models.UserProfileWithStatistics, error)
	// Create a new user along with their profile and statistics in a transaction
	CreateUser(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error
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

func (r *PostgresUserRepository) GetUserById(userId int64) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE username = $1", username)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetProfileByUserId(userId int64) (*models.UserProfile, error) {
	var profile models.UserProfile
	tableName := models.UserProfile{}.TableName()
	err := r.db.SelectOne(&profile, "SELECT * FROM "+tableName+" WHERE user_id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *PostgresUserRepository) GetStatisticsByUserId(userId int64) (*models.UserStatistics, error) {
	var statistics models.UserStatistics
	tableName := models.UserStatistics{}.TableName()
	err := r.db.SelectOne(&statistics, "SELECT * FROM "+tableName+" WHERE user_id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &statistics, nil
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

func (r *PostgresUserRepository) GetUserProfileWithStatistics(userId int64) (*models.UserProfileWithStatistics, error) {
	var profile models.UserProfileWithStatistics
	profilesTable := models.UserProfile{}.TableName()
	statisticTable := models.UserStatistics{}.TableName()

	err := r.db.SelectOne(&profile, "SELECT * FROM "+profilesTable+" p JOIN "+statisticTable+" s ON p.user_id = s.user_id WHERE p.user_id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}
