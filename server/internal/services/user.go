package services

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/SoWieMarkus/schmubble/server/internal/errors"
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
	games          repositories.SchmubbleRepository
}

func NewUserService(
	passwordHasher authentication.PasswordHasher,
	tokenGenerator authentication.TokenGenerator,
	eventBus events.EventBusInterface,
	users repositories.UserRepository,
	games repositories.SchmubbleRepository,
) *UserService {
	return &UserService{
		passwordHasher: passwordHasher,
		tokenGenerator: tokenGenerator,
		events:         eventBus,
		users:          users,
		games:          games,
	}
}

var (
	ErrUserServiceUsernameAlreadyRegistered = errors.NewError(400, "service.user.username_already_registered", "username is already registered")
	ErrUserServiceUserNotFound              = errors.NewError(404, "service.user.not_found", "user not found")
	ErrUserServicePasswordMismatch          = errors.NewError(401, "service.user.password_mismatch", "password does not match")
	ErrUserServiceUnknown                   = errors.NewError(500, "service.user.unknown", "unknown error occurred")
)

// Logs in a user with the given username and password
func (s *UserService) Login(username, password string) (*string, error) {
	// Check if a user with the given username exists
	user, err := s.users.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	if user == nil {
		return nil, &ErrUserServiceUserNotFound
	}

	// Check if the provided password matches the stored hashed password
	if !s.passwordHasher.Compare(user.Password, password) {
		return nil, &ErrUserServicePasswordMismatch
	}

	// Create an authentication token for the user
	token, err := s.tokenGenerator.Generate(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}
	return token, nil
}

// Registers a new user with the given username, and password
func (s *UserService) Register(username, password string) (*string, error) {
	// Check if a user with the given username already exists
	existingUser, err := s.users.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	if existingUser != nil {
		return nil, &ErrUserServiceUsernameAlreadyRegistered
	}

	// Hash the password
	hashedPassword, err := s.passwordHasher.Hash(password)
	if err != nil {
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

	// Save the user and profile in a transaction
	if err := s.users.CreateUser(user, profile); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Publish user creation for mail service
	userCreatedEvent := events.UserCreated{UserID: user.ID}
	s.events.Publish(userCreatedEvent)

	token, err := s.tokenGenerator.Generate(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}

// Gets the public user profile by user ID
func (s *UserService) GetUserProfileByUserID(userID int64) (*models.UserProfileWithStatistics, error) {
	profile, err := s.users.GetUserProfileByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}
	if profile == nil {
		return nil, &ErrUserServiceUserNotFound
	}

	// Statistics can be nil
	stats, err := s.games.GetStatisticsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user schmubble statistics: %w", err)
	}

	return &models.UserProfileWithStatistics{
		UserProfile:         *profile,
		SchmubbleStatistics: stats,
	}, nil
}
