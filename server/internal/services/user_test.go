package services

import (
	"reflect"
	"testing"

	coreTests "github.com/SoWieMarkus/schmubble/core/testlib"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

type mockPasswordHasher struct {
	HashedPassword map[string]string
}

func (m *mockPasswordHasher) Hash(password string) (*string, error) {
	hashed := m.HashedPassword[password]
	return &hashed, nil
}

func (m *mockPasswordHasher) Compare(hashedPassword, password string) bool {
	hashed := m.HashedPassword[password]
	if hashed == "" {
		return false
	}
	return hashed == hashedPassword
}

func TestUserService_NewUserService(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	events := &testlib.MockEventBus{}
	userRepository := repositories.NewPostgresUserRepository(&db)
	gamesRepository := repositories.NewPostgresSchmubbleRepository(&db)
	passwordHasher := &mockPasswordHasher{}
	tokenGenerator := &testlib.MockTokenGenerator{}

	userService := NewUserService(passwordHasher, tokenGenerator, events, userRepository, gamesRepository)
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
		name                string
		username            string
		password            string
		seedings            []any
		expectedUser        *models.User
		expectedUserProfile *models.UserProfile
		expectedError       error
	}{
		{
			name:     "Successful registration",
			username: "newuser",
			password: "securepassword",
			expectedUser: &models.User{
				ID:       1,
				Username: "newuser",
				Password: "hashedsecurepassword",
				UserRole: models.UserRoleUser,
			},
			expectedUserProfile: &models.UserProfile{
				UserID:      1,
				DisplayName: "newuser",
				Avatar:      "default",
				Elo:         500,
				Online:      false,
			},
		},
		{
			name:     "Username already registered",
			username: "existinguser",
			password: "anotherpassword",
			seedings: []any{
				&models.User{Username: "existinguser"},
			},
			expectedError: &ErrUserServiceUsernameAlreadyRegistered,
		},
	}

	passwordHasher := &mockPasswordHasher{
		HashedPassword: map[string]string{
			"securepassword":  "hashedsecurepassword",
			"anotherpassword": "hashedanotherpassword",
		},
	}
	mockToken := coreTests.Ptr("mocked_jwt_token")
	generator := &testlib.MockTokenGenerator{
		MockGenerateFunc: func(userID int64) (*string, error) {
			return mockToken, nil
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			events := testlib.NewMockEventBus()

			userRepository := repositories.NewPostgresUserRepository(&db)
			gamesRepository := repositories.NewPostgresSchmubbleRepository(&db)
			userService := NewUserService(passwordHasher, generator, events, userRepository, gamesRepository)

			if tt.seedings != nil {
				if err := db.Insert(tt.seedings...); err != nil {
					t.Fatalf("Failed to seed database: %v", err)
				}
			}

			token, err := userService.Register(tt.username, tt.password)
			if !coreTests.CompareErrors(err, tt.expectedError) {
				t.Fatalf("Expected error %v, got %v", tt.expectedError, err)
			}

			if tt.expectedError != nil {
				if token != nil {
					t.Errorf("Expected token to be nil on error, got %v", *token)
				}

				// Ensure no additional user was created
				var count int
				err = db.SelectOne(&count, "SELECT COUNT(*) FROM "+models.User{}.TableName())
				if err != nil {
					t.Fatalf("Failed to count users: %v", err)
				}
				if count != len(tt.seedings) {
					t.Errorf("Expected user count to remain 1, got %d", count)
				}
				return
			}

			user, err := userRepository.GetUserByUsername(tt.username)
			if err != nil {
				t.Fatalf("Failed to retrieve user after registration: %v", err)
			}
			profile, err := userRepository.GetUserProfileByUserID(user.ID)
			if err != nil {
				t.Fatalf("Failed to retrieve user profile after registration: %v", err)
			}

			// Set CreatedAt for comparison
			tt.expectedUser.CreatedAt = user.CreatedAt
			tt.expectedUserProfile.CreatedAt = profile.CreatedAt

			if !reflect.DeepEqual(user, tt.expectedUser) {
				t.Errorf("Expected user %+v, got %+v", tt.expectedUser, user)
			}

			if !reflect.DeepEqual(profile, tt.expectedUserProfile) {
				t.Errorf("Expected user profile %+v, got %+v", tt.expectedUserProfile, profile)
			}

			if !reflect.DeepEqual(token, mockToken) {
				t.Errorf("Expected token %v, got %v", *mockToken, *token)
			}
		})
	}
}

func TestUserService_Login(t *testing.T) {
	tests := []struct {
		name          string
		username      string
		password      string
		seedings      []any
		expectedError error
	}{
		{
			name:     "Successful login",
			username: "existinguser",
			password: "correctpassword",
			seedings: []any{
				&models.User{Username: "existinguser", Password: "hashedpassword"},
			},
		},
		{
			name:          "User not found",
			username:      "nonexistentuser",
			password:      "anyPassword",
			expectedError: &ErrUserServiceUserNotFound,
		},
		{
			name:     "Incorrect password",
			username: "existinguser",
			password: "wrongpassword",
			seedings: []any{
				&models.User{Username: "existinguser", Password: "hashedpassword"},
			},
			expectedError: &ErrUserServicePasswordMismatch,
		},
	}

	passwordHasher := &mockPasswordHasher{HashedPassword: map[string]string{
		"correctpassword": "hashedpassword",
		"anyPassword":     "wronghashedpassword",
		"wrongpassword":   "wronghashedpassword",
	}}
	mockToken := coreTests.Ptr("mocked_jwt_token")
	generator := &testlib.MockTokenGenerator{
		MockGenerateFunc: func(userID int64) (*string, error) {
			return mockToken, nil
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			events := testlib.NewMockEventBus()

			userRepository := repositories.NewPostgresUserRepository(&db)
			gamesRepository := repositories.NewPostgresSchmubbleRepository(&db)
			userService := NewUserService(
				passwordHasher,
				generator,
				events,
				userRepository,
				gamesRepository,
			)

			if tt.seedings != nil {
				if err := db.Insert(tt.seedings...); err != nil {
					t.Fatalf("Failed to seed database: %v", err)
				}
			}

			token, err := userService.Login(tt.username, tt.password)
			if !coreTests.CompareErrors(err, tt.expectedError) {
				t.Fatalf("Expected error %v, got %v", tt.expectedError, err)
			}
			if tt.expectedError != nil {
				if token != nil {
					t.Errorf("Expected token to be nil on error, got %v", *token)
				}
				return
			}

			if !reflect.DeepEqual(token, mockToken) {
				t.Errorf("Expected token %v, got %v", *mockToken, *token)
			}
		})
	}
}

func TestUserService_GetUserProfileByUserID(t *testing.T) {
	tests := []struct {
		name                string
		userID              int64
		seedings            []any
		expectedUserProfile *models.UserProfileWithStatistics
		expectedError       error
	}{
		{
			name:   "User profile found without statistics",
			userID: 1,
			seedings: []any{
				&models.UserProfile{UserID: 1, DisplayName: "TestUser", Avatar: "avatar1", Elo: 600, Online: true},
			},
			expectedUserProfile: &models.UserProfileWithStatistics{
				UserProfile:         models.UserProfile{UserID: 1, DisplayName: "TestUser", Avatar: "avatar1", Elo: 600, Online: true},
				SchmubbleStatistics: nil,
			},
		},
		{
			name:          "User profile not found",
			userID:        999,
			expectedError: &ErrUserServiceUserNotFound,
		},
		{
			name:   "User profile found with statistics",
			userID: 1,
			seedings: []any{
				&models.UserProfile{UserID: 1, DisplayName: "TestUser", Avatar: "avatar1", Elo: 600, Online: true},
				&models.SchmubbleStatistics{UserID: 1, GamesPlayed: 10},
			},
			expectedUserProfile: &models.UserProfileWithStatistics{
				UserProfile:         models.UserProfile{UserID: 1, DisplayName: "TestUser", Avatar: "avatar1", Elo: 600, Online: true},
				SchmubbleStatistics: &models.SchmubbleStatistics{UserID: 1, GamesPlayed: 10},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			events := testlib.NewMockEventBus()

			userRepository := repositories.NewPostgresUserRepository(&db)
			gamesRepository := repositories.NewPostgresSchmubbleRepository(&db)
			userService := NewUserService(
				&mockPasswordHasher{},
				&testlib.MockTokenGenerator{},
				events,
				userRepository,
				gamesRepository,
			)
			if tt.seedings != nil {
				if err := db.Insert(tt.seedings...); err != nil {
					t.Fatalf("Failed to seed database: %v", err)
				}
			}

			profile, err := userService.GetUserProfileByUserID(tt.userID)
			if !coreTests.CompareErrors(err, tt.expectedError) {
				t.Fatalf("Expected error %v, got %v", tt.expectedError, err)
			}
			if tt.expectedError != nil {
				return
			}

			if !reflect.DeepEqual(profile, tt.expectedUserProfile) {
				t.Errorf("Expected profile %+v, got %+v", tt.expectedUserProfile, profile)
			}
		})
	}
}
