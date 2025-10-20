package services

import (
	"fmt"
	"time"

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
	authentication authentication.AuthenticationManager
	events         events.EventBusInterface
	users          repositories.UserRepository
}

func NewUserService(
	authentication authentication.AuthenticationManager,
	eventBus events.EventBusInterface,
	users repositories.UserRepository,
) *UserService {
	return &UserService{
		authentication: authentication,
		events:         eventBus,
		users:          users,
	}
}

// Logs in a user with the given email and password
func (s *UserService) Login(email, password string) (*string, error) {
	// Check if a user with the given email exists
	user, err := s.users.GetUserByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}

	// Check if the provided password matches the stored hashed password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("invalid password: %w", err)
	}

	// Create an authentication token for the user
	token, err := s.authentication.CreateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create authentication token: %w", err)
	}
	return token, nil
}

// Registers a new user with the given username, email, and password
func (s *UserService) Register(username, email, password string) (*string, error) {
	if existingUser, _ := s.users.GetUserByEmail(email); existingUser != nil {
		return nil, fmt.Errorf("email is already registered")
	}

	// Hash the password
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), HashCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash the password: %w", err)
	}
	hashedPassword := string(bytes)

	// Create the user with role "user"
	user := &models.User{
		Email:     email,
		Password:  hashedPassword,
		UserRole:  models.UserRoleUser,
		CreatedAt: time.Now(),
	}
	profile := &models.UserProfile{
		DisplayName: username,
		Elo:         500,
		Online:      false,
	}
	statistics := &models.Statistics{}

	// Save the user, profile, and statistics in a transaction
	if err := s.users.CreateUser(user, profile, statistics); err != nil {
		return nil, fmt.Errorf("failed to create the user: %w", err)
	}

	// Publish user creation for mail service
	userCreatedEvent := events.UserCreated{UserID: user.ID}
	s.events.Publish(userCreatedEvent)

	token, err := s.authentication.CreateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create authentication token: %w", err)
	}
	return token, nil
}

// Retrieves the public profile of a user by their ID
func (s *UserService) GetPublicUserProfile(userID int64) (*models.PublicUserProfile, error) {
	// Get the user profile by user ID
	profile, err := s.users.GetProfileByUserId(userID)
	if err != nil {
		return nil, fmt.Errorf("user profile not found: %w", err)
	}
	if profile == nil {
		return nil, fmt.Errorf("user profile not found")
	}
	statistics, err := s.users.GetStatisticsByUserId(userID)
	if err != nil {
		return nil, fmt.Errorf("user statistics not found: %w", err)
	}
	if statistics == nil {
		return nil, fmt.Errorf("user statistics not found")
	}
	publicProfile := &models.PublicUserProfile{
		Profile:    *profile,
		Statistics: *statistics,
	}
	return publicProfile, nil
}
