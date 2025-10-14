package services

import (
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
	user, err := s.userRepository.Create(username, email, string(bytes), models.UserRoleUser)
	if err != nil {
		return err
	}

	// Create associated player and statistics records
	_, err = s.playerRepository.Create(user.ID, username)
	if err != nil {
		return err
	}

	_, err = s.statisticsRepository.Create(user.ID)
	if err != nil {
		return err
	}

	return nil
}
