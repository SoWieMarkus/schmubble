package services

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"

	testRepos "github.com/SoWieMarkus/schmubble/server/testlib/repositories"
)

type mockPasswordHasher struct {
	HashedPassword  string
	PasswordMatches bool
}

func (m *mockPasswordHasher) Hash(password string) (*string, error) {
	return &m.HashedPassword, nil
}

func (m *mockPasswordHasher) Compare(hashedPassword, password string) bool {
	return m.PasswordMatches
}

func TestUserService_NewUserService(t *testing.T) {
	events := &testlib.MockEventBus{}
	userRepository := &testRepos.MockUserRepository{}
	passwordHasher := &mockPasswordHasher{}
	tokenGenerator := &testlib.MockTokenGenerator{}

	userService := NewUserService(passwordHasher, tokenGenerator, events, userRepository)
	if userService == nil {
		panic("Failed to create UserService")
	}
	if userService.events != events {
		t.Errorf("Expected events to be set correctly")
	}
	if userService.users == nil {
		t.Errorf("Expected users to be set correctly")
	}
	if userService.passwordHasher != passwordHasher {
		t.Errorf("Expected passwordHasher to be set correctly")
	}
	if userService.tokenGenerator != tokenGenerator {
		t.Errorf("Expected tokenGenerator to be set correctly")
	}
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name               string
		usernameExists     bool
		expectedUser       *models.User
		expectedProfile    *models.UserProfile
		expectedStatistics *models.UserStatistics
		username           string
		password           string
		expectedError      error
	}{
		{
			name:           "user with username already exists",
			usernameExists: true,
			username:       "existinguser",
			password:       "securepassword",
			expectedError:  ErrUserServiceUsernameAlreadyRegistered,
		},
		{
			name:           "successful registration",
			usernameExists: false,
			username:       "newuser",
			password:       "securepassword",
			expectedError:  nil,
			expectedUser: &models.User{
				Username: "newuser",
				Password: "hashedpassword",
				UserRole: models.UserRoleUser,
			},
			expectedProfile: &models.UserProfile{
				DisplayName: "newuser",
				Avatar:      "default",
				Elo:         500,
			},
			expectedStatistics: &models.UserStatistics{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eventsBus := &testlib.MockEventBus{}
			userRepository := &testRepos.MockUserRepository{
				MockUsernameExists: tt.usernameExists,
				CreateUserFunc: func(user *models.User, profile *models.UserProfile, statistics *models.UserStatistics) error {
					if !reflect.DeepEqual(user, tt.expectedUser) {
						t.Errorf("Expected user = %+v, got = %+v", tt.expectedUser, user)
					}
					if !reflect.DeepEqual(profile, tt.expectedProfile) {
						t.Errorf("Expected profile = %+v, got = %+v", tt.expectedProfile, profile)
					}
					if !reflect.DeepEqual(statistics, tt.expectedStatistics) {
						t.Errorf("Expected statistics = %+v, got = %+v", tt.expectedStatistics, statistics)
					}

					// Simulate setting the user ID after creation
					user.ID = 1
					profile.UserID = 1
					statistics.UserID = 1
					return nil
				},
			}

			passwordHasher := &mockPasswordHasher{
				HashedPassword:  "hashedpassword",
				PasswordMatches: true,
			}

			mockToken := testlib.Ptr("mocked_jwt_token")
			generator := &testlib.MockTokenGenerator{
				MockGenerateFunc: func(userID int64) (*string, error) {
					return mockToken, nil
				},
			}

			userService := NewUserService(passwordHasher, generator, eventsBus, userRepository)
			token, err := userService.Register(tt.username, tt.password)

			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("CreateGame() error = %v, want %v", err, tt.expectedError)
			}

			if tt.expectedError != nil {
				return
			}

			if !reflect.DeepEqual(token, mockToken) {
				t.Errorf("Expected token = %v, got = %v", mockToken, token)
			}

			// Verify that UserCreated event was published
			publishedEvents := eventsBus.GetPublishedEvents()
			if len(publishedEvents) == 0 {
				t.Errorf("Expected at least one event to be published, got none")
			}

			if event, ok := publishedEvents[0].(events.UserCreated); !ok {
				t.Errorf("Expected event of type UserCreated, got %T", publishedEvents[0])
			} else if event.UserID != 1 {
				t.Errorf("Expected UserCreated event with UserID %d, got %d", 1, event.UserID)
			}
		})
	}
}
