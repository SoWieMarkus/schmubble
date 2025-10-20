package services

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 256
	MinUsernameLength = 2
	MaxUsernameLength = 32
	HashCost          = bcrypt.DefaultCost
)

type UserService struct {
	authentication authentication.AuthenticationManagerInterface
	events         events.EventBusInterface
	users          repositories.UserRepository
}

func NewUserService(
	authentication authentication.AuthenticationManagerInterface,
	eventBus events.EventBusInterface,
	users repositories.UserRepository,
) *UserService {
	return &UserService{
		authentication: authentication,
		events:         eventBus,
		users:          users,
	}
}

// Logs in a user with the given username and password
func (s *UserService) Login(username, password string) (*string, error) {
	// Check if a user with the given username exists
	user := s.users.GetUserByUsername(username)
	if user == nil {
		return nil, fmt.Errorf("failed to find user by username")
	}

	// Check if the provided password matches the stored hashed password
	if err := s.authentication.ComparePassword(user.Password, password); err != nil {
		return nil, fmt.Errorf("invalid password: %w", err)
	}

	// Create an authentication token for the user
	token, err := s.authentication.CreateJWTToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create authentication token: %w", err)
	}
	return token, nil
}

// Registers a new user with the given username, and password
func (s *UserService) Register(username, password string) (*string, error) {
	if exists := s.users.UsernameExists(username); exists {
		return nil, fmt.Errorf("username is already registered")
	}

	// Hash the password
	hashedPassword, err := s.authentication.HashPassword(password)
	if err != nil || hashedPassword == nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create the user with role "user"
	user := &models.User{
		Username: username,
		Password: *hashedPassword,
		UserRole: models.UserRoleUser,
	}
	profile := &models.UserProfile{
		DisplayName: username,
		Avatar:      "default",
		Elo:         500,
		Online:      false,
	}
	statistics := &models.UserStatistics{}

	// Save the user, profile, and statistics in a transaction
	if err := s.users.CreateUser(user, profile, statistics); err != nil {
		return nil, fmt.Errorf("failed to create the user: %w", err)
	}

	// Publish user creation for mail service
	userCreatedEvent := events.UserCreated{UserID: user.ID}
	s.events.Publish(userCreatedEvent)

	token, err := s.authentication.CreateJWTToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create authentication token: %w", err)
	}
	return token, nil
}

// Retrieves the public profile of a user by their ID
func (s *UserService) GetPublicUserProfile(userID int64) *models.UserProfileWithStatistics {
	return s.users.GetUserProfileWithStatistics(userID)
}
