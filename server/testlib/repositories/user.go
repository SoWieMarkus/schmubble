package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockUserRepository struct {
	MockUserByUsername         map[string]*models.User
	MockUserById               map[int64]*models.User
	UpdateUserOnlineStatusFunc func(userID int64, online bool) error
	CreateUserFunc             func(user *models.User, profile *models.UserProfile) error
	MockUserProfileByUserID    map[int64]*models.UserProfile
}

func (m *MockUserRepository) GetUserByUsername(username string) (*models.User, error) {
	if user, ok := m.MockUserByUsername[username]; ok {
		return user, nil
	}
	return nil, nil
}

func (m *MockUserRepository) GetUserById(userID int64) (*models.User, error) {
	if user, ok := m.MockUserById[userID]; ok {
		return user, nil
	}
	return nil, nil
}

func (m *MockUserRepository) CreateUser(user *models.User, profile *models.UserProfile) error {
	return m.CreateUserFunc(user, profile)
}

func (m *MockUserRepository) UpdateUserOnlineStatus(userID int64, online bool) error {
	return m.UpdateUserOnlineStatusFunc(userID, online)
}

func (m *MockUserRepository) GetUserProfileByUserID(userID int64) (*models.UserProfile, error) {
	if profile, ok := m.MockUserProfileByUserID[userID]; ok {
		return profile, nil
	}
	return nil, nil
}

func (m *MockUserRepository) GetUserProfilesByUserIDs(userIDs []int64) (map[int64]*models.UserProfile, error) {
	result := make(map[int64]*models.UserProfile)
	for _, id := range userIDs {
		if profile, ok := m.MockUserProfileByUserID[id]; ok {
			result[id] = profile
		}
	}
	return result, nil
}
