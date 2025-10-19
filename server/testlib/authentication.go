package testlib

import "fmt"

type MockAuthenticationManager struct{}

func NewMockAuthenticationManager() *MockAuthenticationManager {
	return &MockAuthenticationManager{}
}

func (m *MockAuthenticationManager) CreateToken(userId int64) (*string, error) {
	token := fmt.Sprintf("user-%d", userId)
	return &token, nil
}
