package repository

import (
	"github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/models"
	profile "github.com/SoWieMarkus/schmubble/server/internal/domains/profile/models"
)

type Repository interface {
	// Get a user by their ID
	GetUserById(userID int64) (*models.User, error)
	// Get a user by their username
	GetUserByUsername(username string) (*models.User, error)
	// Create a new user along with their profile in a transaction
	CreateUser(user *models.User, profile *profile.Profile) error
}
