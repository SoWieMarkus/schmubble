package repositories

import "github.com/SoWieMarkus/schmubble/server/internal/models"

type FriendshipSeeding struct {
	UserID   int64
	FriendID int64
}

type MockFriendshipRepository struct {
	friendships                         map[int64][]int64
	requests                            map[int64][]int64
	DeleteFriendshipsByUserIdCalledWith map[int64]bool
	nextID                              int64
}

func NewMockFriendshipRepository() *MockFriendshipRepository {
	return &MockFriendshipRepository{
		friendships:                         make(map[int64][]int64),
		requests:                            make(map[int64][]int64),
		DeleteFriendshipsByUserIdCalledWith: make(map[int64]bool),
		nextID:                              1,
	}
}

func (m *MockFriendshipRepository) DeleteFriendshipsByUserId(userID int64) error {
	m.DeleteFriendshipsByUserIdCalledWith[userID] = true
	return nil
}

func (m *MockFriendshipRepository) GetIncomingFriendRequests(userID int64) ([]*models.FriendshipRequest, error) {
	var result []*models.FriendshipRequest
	return result, nil
}

func (m *MockFriendshipRepository) GetOutgoingFriendRequests(userID int64) ([]*models.FriendshipRequest, error) {
	var result []*models.FriendshipRequest
	return result, nil
}

func (m *MockFriendshipRepository) SeedFriendships(seeds ...FriendshipSeeding) {
	for _, seed := range seeds {
		m.friendships[seed.UserID] = append(m.friendships[seed.UserID], seed.FriendID)
		m.friendships[seed.FriendID] = append(m.friendships[seed.FriendID], seed.UserID)
	}
}

func (m *MockFriendshipRepository) SeedFriendshipRequests(seeds ...FriendshipSeeding) {
	for _, seed := range seeds {
		m.requests[seed.UserID] = append(m.requests[seed.UserID], seed.FriendID)
	}
}
