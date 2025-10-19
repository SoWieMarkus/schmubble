package repositories

type MockFriendshipRepository struct {
	friendships map[int64][]int64
	requests    map[int64][]int64
	nextID      int64
}

func NewMockFriendshipRepository() *MockFriendshipRepository {
	return &MockFriendshipRepository{
		friendships: make(map[int64][]int64),
		requests:    make(map[int64][]int64),
		nextID:      1,
	}
}

func (m *MockFriendshipRepository) DeleteFriendshipsByUserId(userID int64) error {
	delete(m.friendships, userID)
	delete(m.requests, userID)
	return nil
}
