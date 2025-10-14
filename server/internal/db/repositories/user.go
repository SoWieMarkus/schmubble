package repositories

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type UserRepository interface {
	Create(username string, email string, hashPassword string, role models.UserRole) (*models.User, error)
}

type PostgresUserRepository struct {
	DB *db.Database
}

func NewPostgresUserRepository(db *db.Database) *PostgresUserRepository {
	return &PostgresUserRepository{DB: db}
}

func (r *PostgresUserRepository) Create(username string, email string, hashPassword string, role models.UserRole) (*models.User, error) {
	user := &models.User{
		Username:  username,
		Email:     email,
		Password:  hashPassword,
		CreatedAt: time.Now(),
		UserRole:  role,
	}
	if err := r.DB.Insert(user); err != nil {
		return nil, err
	}
	return user, nil
}
