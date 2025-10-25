package repositories

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresUserRepository_NewPostgresUserRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	userRepository := NewPostgresUserRepository(&db)
	if userRepository == nil {
		t.Fatalf("Expected NewPostgresUserRepository to return a non-nil repository")
	}

	if userRepository.db != &db {
		t.Fatalf("Expected repository db to be set correctly")
	}

	if !db.TableExists(models.User{}) {
		t.Fatalf("Expected User table to be created")
	}
	if !db.TableExists(models.UserProfile{}) {
		t.Fatalf("Expected Profile table to be created")
	}
}

func TestPostgresUserRepository_GetUserById(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		userID         int64
		expectedUser   *models.User
	}{
		{
			name: "user exists",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
			},
			userID:       1,
			expectedUser: &models.User{ID: 1, Username: "userone"},
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
			},
			userID:       999,
			expectedUser: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisitingUsers...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			user, err := userRepository.GetUserById(tt.userID)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if !reflect.DeepEqual(user, tt.expectedUser) {
				t.Fatalf("expected user = %+v, got = %+v", tt.expectedUser, user)
			}
		})
	}
}

func TestPostgresUserRepository_GetUserByUsername(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		username       string
		expected       *models.User
	}{
		{
			name: "user exists",
			exisitingUsers: []any{
				&models.User{Username: "userone"},
				&models.User{Username: "usertwo"},
			},
			username: "userone",
			expected: &models.User{ID: 1, Username: "userone"},
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				&models.User{Username: "userone"},
			},
			username: "usertwo",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisitingUsers...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			user, err := userRepository.GetUserByUsername(tt.username)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if !reflect.DeepEqual(user, tt.expected) {
				t.Fatalf("expected user = %+v, got = %+v", tt.expected, user)
			}
		})
	}
}

func TestPostgresUserRepository_GetUserProfileByUserID(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		userID         int64
		expected       *models.UserProfile
	}{
		{
			name: "user exists",
			exisitingUsers: []any{
				&models.UserProfile{UserID: 1, DisplayName: "userone", Avatar: "default", Elo: 500, Online: false},
				&models.UserProfile{UserID: 2, DisplayName: "usertwo", Avatar: "default", Elo: 500, Online: false},
			},
			userID:   1,
			expected: &models.UserProfile{UserID: 1, DisplayName: "userone", Avatar: "default", Elo: 500, Online: false},
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				&models.UserProfile{UserID: 1, DisplayName: "userone", Avatar: "default", Elo: 500, Online: false},
			},
			userID:   999,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisitingUsers...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			profile, err := userRepository.GetUserProfileByUserID(tt.userID)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if !reflect.DeepEqual(profile, tt.expected) {
				t.Fatalf("expected profile = %+v, got = %+v", tt.expected, profile)
			}
		})
	}
}

func TestPostgresUserRepository_CreateUser(t *testing.T) {
	tests := []struct {
		name           string
		exisiting      []any
		user           *models.User
		profile        *models.UserProfile
		expectedUserID int64
		wantErr        bool
	}{
		{
			name: "Valid user",
			exisiting: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
			},
			user:           &models.User{Username: "newuser"},
			profile:        &models.UserProfile{DisplayName: "New User"},
			expectedUserID: 3,
			wantErr:        false,
		},
		{
			name: "User with existing username exists",
			exisiting: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
			},
			user:           &models.User{Username: "userone"},
			profile:        &models.UserProfile{DisplayName: "User One"},
			expectedUserID: 3,
			wantErr:        true,
		},
		{
			name:      "Pass nil as user",
			exisiting: []any{},
			user:      nil,
			profile:   &models.UserProfile{DisplayName: "User One"},
			wantErr:   true,
		},
		{
			name:      "Pass nil as profile",
			exisiting: []any{},
			user:      &models.User{Username: "userone"},
			profile:   nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisiting...); err != nil {
				t.Fatalf("failed to insert seeting data: %v", err)
			}

			err := userRepository.CreateUser(tt.user, tt.profile)
			if (err != nil) != tt.wantErr {
				t.Fatalf("failed to create user: %v", err)
			}

			userTableName := models.User{}.TableName()
			profileTableName := models.UserProfile{}.TableName()

			if tt.wantErr {
				// Validate rollback of transaction
				var userCount int
				if err := db.SelectOne(&userCount, "SELECT COUNT(*) FROM "+userTableName+" WHERE id = ?", tt.expectedUserID); err != nil {
					t.Errorf("failed to count users: %v", err)
				}
				if userCount > 0 {
					t.Errorf("User creation should have been rolled back")
				}

				var profileCount int
				if err := db.SelectOne(&profileCount, "SELECT COUNT(*) FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserID); err != nil {
					t.Errorf("failed to count profiles: %v", err)
				}
				if profileCount > 0 {
					t.Errorf("Profile creation should have been rolled back")
				}
				return
			}

			if tt.user.ID != tt.expectedUserID {
				t.Errorf("expected user_id = %v, got = %v", tt.expectedUserID, tt.user.ID)
			}

			// Validate user created
			var createdUser models.User
			if err = db.SelectOne(&createdUser, "SELECT * FROM "+userTableName+" WHERE id = ?", tt.expectedUserID); err != nil {
				t.Errorf("Expected user to be created with id %v: %v", tt.expectedUserID, err)
			}
			if createdUser.Username != tt.user.Username {
				t.Errorf("Expected user username %v, got %v", tt.user.Username, createdUser.Username)
			}

			// Verify profile was created
			var createdProfile models.UserProfile
			if err = db.SelectOne(&createdProfile, "SELECT * FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserID); err != nil {
				t.Errorf("Expected profile to be created for user %v: %v", tt.expectedUserID, err)
			}
			if createdProfile.DisplayName != tt.profile.DisplayName {
				t.Errorf("Expected profile display_name %v, got %v", tt.profile.DisplayName, createdProfile.DisplayName)
			}
		})
	}
}

func TestPostgresUserRepository_UpdateUserOnlineStatus(t *testing.T) {
	tests := []struct {
		name            string
		exisiting       []any
		userID          int64
		otherUserID     int64
		online          bool
		otherUserOnline bool
		expectedError   bool
		userShouldExist bool
	}{
		{
			name: "update existing user's online status to true",
			exisiting: []any{
				&models.UserProfile{UserID: 1, Online: false},
				&models.UserProfile{UserID: 2, Online: false},
			},
			userID:          1,
			otherUserID:     2,
			online:          true,
			otherUserOnline: false,
			expectedError:   false,
			userShouldExist: true,
		},
		{
			name: "update existing user's online status to false",
			exisiting: []any{
				&models.UserProfile{UserID: 1, Online: true},
				&models.UserProfile{UserID: 2, Online: true},
			},
			userID:          2,
			otherUserID:     1,
			online:          false,
			otherUserOnline: true,
			expectedError:   false,
			userShouldExist: true,
		},
		{
			name: "update non-existing user's online status",
			exisiting: []any{
				&models.UserProfile{UserID: 3, Online: true},
			},
			userID:          999,
			online:          true,
			otherUserID:     3,
			otherUserOnline: true,
			expectedError:   false,
			userShouldExist: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisiting...); err != nil {
				t.Fatalf("Failed to insert test data: %v", err)
			}

			err := userRepository.UpdateUserOnlineStatus(tt.userID, tt.online)
			if (err != nil) != tt.expectedError {
				t.Fatalf("expected error = %v, got = %v", tt.expectedError, err)
			}

			var userProfile models.UserProfile
			err = db.SelectOne(&userProfile, "SELECT * FROM "+models.UserProfile{}.TableName()+" WHERE user_id = ?", tt.userID)

			if (err == nil) != tt.userShouldExist {
				t.Fatalf("expected no error, got = %v", err)
			}

			if !tt.userShouldExist {
				return
			}

			if tt.expectedError {
				if userProfile.Online == tt.online {
					t.Fatalf("expected online status to not be updated due to error")
				}
				return
			}

			if userProfile.Online != tt.online {
				t.Fatalf("expected online status = %v, got = %v", tt.online, userProfile.Online)
			}

			var otherUser models.UserProfile
			err = db.SelectOne(&otherUser, "SELECT * FROM "+models.UserProfile{}.TableName()+" WHERE user_id = ?", tt.otherUserID)
			if err != nil {
				t.Fatalf("expected no error, got = %v", err)
			}

			if otherUser.Online != tt.otherUserOnline {
				t.Fatalf("expected online status = %v, got = %v", tt.otherUserOnline, otherUser.Online)
			}
		})
	}
}

func TestPostgresUserRepository_GetUserProfilesByUserIDs(t *testing.T) {
	tests := []struct {
		name             string
		exisiting        []any
		userIDs          []int64
		expectedProfiles map[int64]models.UserProfile
	}{
		{
			name: "multiple existing user profiles",
			exisiting: []any{
				&models.UserProfile{UserID: 1, DisplayName: "User One"},
				&models.UserProfile{UserID: 2, DisplayName: "User Two"},
				&models.UserProfile{UserID: 3, DisplayName: "User Three"},
			},
			userIDs: []int64{1, 2},
			expectedProfiles: map[int64]models.UserProfile{
				1: {UserID: 1, DisplayName: "User One"},
				2: {UserID: 2, DisplayName: "User Two"},
			},
		},
		{
			name: "no existing user profiles",
			exisiting: []any{
				&models.UserProfile{UserID: 1, DisplayName: "User One"},
			},
			userIDs:          []int64{2, 3},
			expectedProfiles: map[int64]models.UserProfile{},
		},
		{
			name:             "empty user IDs",
			exisiting:        []any{},
			userIDs:          []int64{},
			expectedProfiles: map[int64]models.UserProfile{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisiting...); err != nil {
				t.Fatalf("Failed to insert test data: %v", err)
			}

			profiles, err := userRepository.GetUserProfilesByUserIDs(tt.userIDs)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if len(profiles) != len(tt.expectedProfiles) {
				t.Fatalf("expected %d profiles, got %d", len(tt.expectedProfiles), len(profiles))
			}

			for userID, expectedProfile := range tt.expectedProfiles {
				profile, exists := profiles[userID]
				if !exists {
					t.Fatalf("expected profile for userID %d not found", userID)
				}
				if !reflect.DeepEqual(*profile, expectedProfile) {
					t.Fatalf("for userID %d, expected profile %+v, got %+v", userID, expectedProfile, profile)
				}
			}
		})
	}
}
