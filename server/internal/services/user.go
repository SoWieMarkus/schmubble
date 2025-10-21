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
	passwordHasher authentication.PasswordHasher
	tokenGenerator authentication.TokenGenerator
	events         events.EventBusInterface
	users          repositories.UserRepository
}

func NewUserService(
	passwordHasher authentication.PasswordHasher,
	tokenGenerator authentication.TokenGenerator,
	eventBus events.EventBusInterface,
	users repositories.UserRepository,
) *UserService {
	return &UserService{
		passwordHasher: passwordHasher,
		tokenGenerator: tokenGenerator,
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
	if !s.passwordHasher.Compare(user.Password, password) {
		return nil, ErrUserServicePasswordMismatch
	}

	// Create an authentication token for the user
	token, err := s.tokenGenerator.Generate(user.ID)
	if err != nil {
		slog.Error("failed to generate token", "err", err)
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
	hashedPassword, err := s.passwordHasher.Hash(password)
	if err != nil {
		slog.Error("failed to hash password", "err", err)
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
		return nil, fmt.Errorf("failed to create the user: %v", err)
	}

	// Publish user creation for mail service
	userCreatedEvent := events.UserCreated{UserID: user.ID}
	s.events.Publish(userCreatedEvent)

	token, err := s.tokenGenerator.Generate(user.ID)
	if err != nil {
		slog.Error("failed to generate token", "err", err)
		return nil, ErrUserServiceUnknown
	}

	slog.Info("registered new user", "username", username)
	return token, nil
}

// Retrieves the public profile of a user by their ID
func (s *UserService) GetPublicUserProfile(userID int64) *models.UserProfileWithStatistics {
	return s.users.GetUserProfileWithStatistics(userID)
}
