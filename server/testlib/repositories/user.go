package repositories

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type UserSeeding struct {
	Email    string
	Username string
}

type MockUserRepository struct {
	users                map[string]*models.User
	profiles             map[int64]*models.UserProfile
	stats                map[int64]*models.Statistics
	DeleteUserCalledWith map[int64]bool
	nextID               int64
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:                make(map[string]*models.User),
		profiles:             make(map[int64]*models.UserProfile),
		stats:                make(map[int64]*models.Statistics),
		DeleteUserCalledWith: make(map[int64]bool),
		nextID:               1,
	}
}

func (m *MockUserRepository) GetUserByEmail(email string) (*models.User, error) {
	if user, exists := m.users[email]; exists {
		return user, nil
	}
	return nil, fmt.Errorf("user not found")
}

func (m *MockUserRepository) GetProfileByUserId(userId int64) (*models.UserProfile, error) {
	if profile, exists := m.profiles[userId]; exists {
		return profile, nil
	}
	return nil, fmt.Errorf("profile not found")
}

func (m *MockUserRepository) GetStatisticsByUserId(userId int64) (*models.Statistics, error) {
	if stats, exists := m.stats[userId]; exists {
		return stats, nil
	}
	return nil, fmt.Errorf("statistics not found")
}

func (m *MockUserRepository) GetUserById(userId int64) (*models.User, error) {
	for _, user := range m.users {
		if user.ID == userId {
			return user, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (m *MockUserRepository) CreateUser(user *models.User, profile *models.UserProfile, statistics *models.Statistics) error {
	if _, exists := m.users[user.Email]; exists {
		return fmt.Errorf("user already exists")
	}

	profile.UserID = m.nextID
	statistics.UserID = m.nextID
	user.ID = m.nextID
	m.nextID++

	m.users[user.Email] = user
	m.profiles[profile.UserID] = profile
	m.stats[statistics.UserID] = statistics
	return nil
}

func (m *MockUserRepository) DeleteUser(userId int64) error {
	m.DeleteUserCalledWith[userId] = true
	if _, err := m.GetUserById(userId); err != nil {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (m *MockUserRepository) Seed(seed ...UserSeeding) {
	for _, s := range seed {
		id := m.nextID
		user := &models.User{
			ID:    id,
			Email: s.Email,
		}
		m.users[s.Email] = user
		profile := &models.UserProfile{
			UserID:      id,
			DisplayName: s.Username,
		}
		m.profiles[id] = profile
		statistics := &models.Statistics{
			UserID: id,
		}
		m.stats[id] = statistics
		m.nextID++
	}
}
