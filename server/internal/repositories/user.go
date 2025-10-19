package repositories

import (
	"database/sql"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type UserRepository interface {
	GetUserById(userId int64) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	GetProfileByUserId(userId int64) (*models.UserProfile, error)
	GetStatisticsByUserId(userId int64) (*models.Statistics, error)
	CreateUser(user *models.User, profile *models.UserProfile, statistics *models.Statistics) error
	DeleteUser(userId int64) error
}

type PostgresUserRepository struct {
	db *db.Database
}

func NewPostgresUserRepository(db *db.Database) *PostgresUserRepository {
	if err := db.CreateTable(
		db.AddTable(models.User{}),
		db.AddTable(models.UserProfile{}),
		db.AddTable(models.Statistics{}),
	); err != nil {
		panic(err)
	}

	return &PostgresUserRepository{db: db}
}

// Get a user by their ID
func (r *PostgresUserRepository) GetUserById(userId int64) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Get a user by their email address
func (r *PostgresUserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	tableName := models.User{}.TableName()
	err := r.db.SelectOne(&user, "SELECT * FROM "+tableName+" WHERE email = $1", email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Get profile for a user by their user ID
func (r *PostgresUserRepository) GetProfileByUserId(userId int64) (*models.UserProfile, error) {
	var profile models.UserProfile
	tableName := models.UserProfile{}.TableName()
	err := r.db.SelectOne(&profile, "SELECT * FROM "+tableName+" WHERE user_id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Get statistics for a user by their user ID
func (r *PostgresUserRepository) GetStatisticsByUserId(userId int64) (*models.Statistics, error) {
	var statistics models.Statistics
	tableName := models.Statistics{}.TableName()
	err := r.db.SelectOne(&statistics, "SELECT * FROM "+tableName+" WHERE user_id = $1", userId)
	if err != nil {
		return nil, err
	}
	return &statistics, nil
}

// Create a new user along with their profile and statistics in a transaction
func (r *PostgresUserRepository) CreateUser(user *models.User, profile *models.UserProfile, statistics *models.Statistics) error {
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

// Delete a user along with their profile and statistics in a transaction
func (r *PostgresUserRepository) DeleteUser(userId int64) error {
	transaction, err := r.db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if err := transaction.Rollback(); err != nil && err != sql.ErrTxDone {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()

	user := &models.User{
		ID:       userId,
		Email:    "",
		Password: "",
		Deleted:  true,
	}
	profile := &models.UserProfile{UserID: userId}
	statistics := &models.Statistics{UserID: userId}

	count, err := transaction.Update(user)
	if err != nil || count == 0 {
		return err
	}

	if _, err := transaction.Delete(profile, statistics); err != nil {
		return err
	}
	return transaction.Commit()
}
