package services

import (
	"errors"
	"fmt"
	"log/slog"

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

var (
	ErrUserServiceUsernameAlreadyRegistered = errors.New("username is already registered")
	ErrUserServiceUserNotFound              = errors.New("user not found")
	ErrUserServicePasswordMismatch          = errors.New("password does not match")
	ErrUserServiceUnknown                   = errors.New("unknown error occurred")
)

// Logs in a user with the given username and password
func (s *UserService) Login(username, password string) (*string, error) {
	// Check if a user with the given username exists
	user := s.users.GetUserByUsername(username)
	if user == nil {
		return nil, ErrUserServiceUserNotFound
	}

	// Check if the provided password matches the stored hashed password
	if !s.authentication.ComparePassword(user.Password, password) {
		return nil, ErrUserServicePasswordMismatch
	}

	// Create an authentication token for the user
	token := s.authentication.CreateJWTToken(user.ID)
	if token == nil {
		return nil, ErrUserServiceUnknown
	}
	return token, nil
}

// Registers a new user with the given username, and password
func (s *UserService) Register(username, password string) (*string, error) {
	if exists := s.users.UsernameExists(username); exists {
		return nil, ErrUserServiceUsernameAlreadyRegistered
	}

	// Hash the password
	hashedPassword := s.authentication.HashPassword(password)
	if hashedPassword == nil {
		return nil, ErrUserServiceUnknown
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

	token := s.authentication.CreateJWTToken(user.ID)
	if token == nil {
		return nil, ErrUserServiceUnknown
	}

	slog.Info("registered new user", "username", username)
	return token, nil
}

// Retrieves the public profile of a user by their ID
func (s *UserService) GetPublicUserProfile(userID int64) *models.UserProfileWithStatistics {
	return s.users.GetUserProfileWithStatistics(userID)
}
