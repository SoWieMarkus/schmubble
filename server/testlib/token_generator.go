package testlib

type MockTokenGenerator struct {
	MockGenerateFunc func(userID int64) (*string, error)
	MockValidateFunc func(token string) (int64, error)
}

func (m *MockTokenGenerator) Generate(userID int64) (*string, error) {
	return m.MockGenerateFunc(userID)
}

func (m *MockTokenGenerator) Validate(token string) (int64, error) {
	return m.MockValidateFunc(token)
}
