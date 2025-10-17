package services

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository       repositories.UserRepository
	playerRepository     repositories.PlayerRepository
	statisticsRepository repositories.StatisticsRepository
}

func NewUserService(userRepo repositories.UserRepository, playerRepo repositories.PlayerRepository, statisticsRepo repositories.StatisticsRepository) *UserService {
	return &UserService{
		userRepository:       userRepo,
		playerRepository:     playerRepo,
		statisticsRepository: statisticsRepo,
	}
}

func (s *UserService) CreateUser(username string, email string, password string) error {
	// Hash the password
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return err
	}

	// Create the user with role "user"
	user := &models.User{
		Username:  username,
		Email:     email,
		Password:  string(bytes),
		UserRole:  models.UserRoleUser,
		CreatedAt: time.Now(),
	}

	if err := s.userRepository.Create(user); err != nil {
		return err
	}

	// Create an associated player record
	player := &models.Player{
		UserID:      user.ID,
		DisplayName: username,
		Elo:         500,
		Online:      false,
	}
	if err := s.playerRepository.Create(player); err != nil {
		return err
	}

	// Create associated statistics record
	statistics := &models.Statistics{
		UserID: user.ID,
	}
	if err := s.statisticsRepository.Create(statistics); err != nil {
		return err
	}

	return nil
}
