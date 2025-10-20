package repositories

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type UserSeeding struct {
	Username string
	Deleted  bool
}

type MockUserRepository struct {
	users                                  map[string]*models.User
	profiles                               map[int64]*models.UserProfile
	stats                                  map[int64]*models.UserStatistics
	DeleteUserCalledWith                   map[int64]bool
	GetUserProfileWithStatisticsCalledWith []int64
	nextID                                 int64
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:                make(map[string]*models.User),
		profiles:             make(map[int64]*models.UserProfile),
		stats:                make(map[int64]*models.UserStatistics),
		DeleteUserCalledWith: make(map[int64]bool),
		nextID:               1,
	}
}

func (m *MockUserRepository) GetUserByUsername(username string) (*models.User, error) {
	if user, exists := m.users[username]; exists {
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

func (m *MockUserRepository) GetStatisticsByUserId(userId int64) (*models.UserStatistics, error) {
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

func (m *MockUserRepository) CreateUser(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error {
	if _, exists := m.users[user.Username]; exists {
		return fmt.Errorf("user already exists")
	}

	profile.UserID = m.nextID
	statistics.UserID = m.nextID
	user.ID = m.nextID
	m.nextID++

	m.users[user.Username] = user
	m.profiles[profile.UserID] = profile
	m.stats[statistics.UserID] = statistics
	return nil
}

func (m *MockUserRepository) GetUserProfileWithStatistics(userId int64) (*models.UserProfileWithStatistics, error) {
	m.GetUserProfileWithStatisticsCalledWith = append(m.GetUserProfileWithStatisticsCalledWith, userId)
	return &models.UserProfileWithStatistics{}, nil
}

func (m *MockUserRepository) Seed(seed ...UserSeeding) {
	for _, s := range seed {
		id := m.nextID
		user := &models.User{
			ID:       id,
			Username: s.Username,
		}
		m.users[s.Username] = user
		profile := &models.UserProfile{
			UserID:      id,
			DisplayName: s.Username,
		}
		m.profiles[id] = profile
		statistics := &models.UserStatistics{
			UserID: id,
		}
		m.stats[id] = statistics
		m.nextID++
	}
}
