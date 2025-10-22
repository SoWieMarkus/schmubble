package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockUserRepository struct {
	MockUsernameExists         bool
	MockUserWithIdExists       map[int64]bool
	MockUserByUsername         *models.User
	MockUserById               *models.User
	MockProfileWithStats       *models.UserProfileWithStatistics
	UpdateUserOnlineStatusFunc func(userID int64, online bool) error
	CreateUserFunc             func(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error
}

func (m *MockUserRepository) GetUserByUsername(username string) *models.User {
	return m.MockUserByUsername
}

func (m *MockUserRepository) GetUserById(userID int64) *models.User {
	return m.MockUserById
}

func (m *MockUserRepository) CreateUser(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error {
	return m.CreateUserFunc(user, profile, statistics)
}

func (m *MockUserRepository) UsernameExists(username string) bool {
	return m.MockUsernameExists
}

func (m *MockUserRepository) GetUserProfileWithStatistics(userID int64) *models.UserProfileWithStatistics {
	return m.MockProfileWithStats
}

func (m *MockUserRepository) UserWithIdExists(userID int64) bool {
	exists, ok := m.MockUserWithIdExists[userID]
	return exists && ok
}

func (m *MockUserRepository) UpdateUserOnlineStatus(userID int64, online bool) error {
	return m.UpdateUserOnlineStatusFunc(userID, online)
}
