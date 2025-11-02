package authentication

import (
	"fmt"

	authEvents "github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/events"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/models"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/repository"
	profile "github.com/SoWieMarkus/schmubble/server/internal/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/errors"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/events"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/security"
)

type Service struct {
	passwordHasher security.PasswordHasher
	tokenGenerator security.TokenGenerator
	events         events.Events
	authentication repository.Repository
}

func NewService(
	passwordHasher security.PasswordHasher,
	tokenGenerator security.TokenGenerator,
	events events.Events,
	authentication repository.Repository,
) *Service {
	return &Service{
		passwordHasher: passwordHasher,
		tokenGenerator: tokenGenerator,
		events:         events,
		authentication: authentication,
	}
}

var (
	ErrUserServiceUsernameAlreadyRegistered = errors.NewError(400, "service.user.username_already_registered", "username is already registered")
	ErrUserServiceUserNotFound              = errors.NewError(404, "service.user.not_found", "user not found")
	ErrUserServicePasswordMismatch          = errors.NewError(401, "service.user.password_mismatch", "password does not match")
	ErrUserServiceUnknown                   = errors.NewError(500, "service.user.unknown", "unknown error occurred")
)

// Logs in a user with the given username and password
func (s *Service) Login(username, password string) (*string, error) {
	// Check if a user with the given username exists
	user, err := s.authentication.GetUserByUsername(username)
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
func (s *Service) Register(username, password string) (*string, error) {
	// Check if a user with the given username already exists
	existingUser, err := s.authentication.GetUserByUsername(username)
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
	profile := &profile.Profile{
		DisplayName: username,
		Avatar:      "default",
		Elo:         500,
		Online:      false,
	}

	// Save the user and profile in a transaction
	if err := s.authentication.CreateUser(user, profile); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Publish user creation for mail service
	userCreatedEvent := authEvents.UserCreated{UserID: user.ID}
	s.events.Publish(userCreatedEvent)

	token, err := s.tokenGenerator.Generate(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}
