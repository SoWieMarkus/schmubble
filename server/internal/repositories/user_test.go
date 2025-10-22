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
	if !db.TableExists(models.UserStatistics{}) {
		t.Fatalf("Expected Statistics table to be created")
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

			user := userRepository.GetUserById(tt.userID)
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

			user := userRepository.GetUserByUsername(tt.username)
			if !reflect.DeepEqual(user, tt.expected) {
				t.Fatalf("expected user = %+v, got = %+v", tt.expected, user)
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
		statistics     *models.UserStatistics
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
			statistics:     &models.UserStatistics{},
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
			statistics:     &models.UserStatistics{},
			expectedUserID: 3,
			wantErr:        true,
		},
		{
			name:       "Pass nil as user",
			exisiting:  []any{},
			user:       nil,
			profile:    &models.UserProfile{DisplayName: "User One"},
			statistics: &models.UserStatistics{},
			wantErr:    true,
		},
		{
			name:       "Pass nil as profile",
			exisiting:  []any{},
			user:       &models.User{Username: "userone"},
			profile:    nil,
			statistics: &models.UserStatistics{},
			wantErr:    true,
		},
		{
			name:       "Pass nil as statistics",
			exisiting:  []any{},
			user:       &models.User{Username: "userone"},
			profile:    &models.UserProfile{DisplayName: "User One"},
			statistics: nil,
			wantErr:    true,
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

			err := userRepository.CreateUser(tt.user, tt.profile, tt.statistics)
			if (err != nil) != tt.wantErr {
				t.Fatalf("failed to create user: %v", err)
			}

			userTableName := models.User{}.TableName()
			profileTableName := models.UserProfile{}.TableName()
			statsTableName := models.UserStatistics{}.TableName()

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

				var statsCount int
				if err := db.SelectOne(&statsCount, "SELECT COUNT(*) FROM "+statsTableName+" WHERE user_id = ?", tt.expectedUserID); err != nil {
					t.Errorf("failed to count statistics: %v", err)
				}
				if statsCount > 0 {
					t.Errorf("Statistics creation should have been rolled back")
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

			// Verify statistics were created
			var createdStats models.UserStatistics
			if err = db.SelectOne(&createdStats, "SELECT * FROM "+statsTableName+" WHERE user_id = ?", tt.expectedUserID); err != nil {
				t.Errorf("Expected statistics to be created for user %v: %v", tt.expectedUserID, err)
			}
		})
	}
}

func TestPostgresUserRepository_GetUserProfileWithStatistics(t *testing.T) {
	tests := []struct {
		name      string
		exisiting []any
		userID    int64
		expected  *models.UserProfileWithStatistics
	}{
		{
			name: "profile and statistics exist",
			exisiting: []any{
				&models.UserProfile{UserID: 1, DisplayName: "UserOne"},
				&models.UserStatistics{UserID: 1,
					Statistics: models.Statistics{
						GamesPlayed: 10,
					},
				},
			},
			userID: 1,
			expected: &models.UserProfileWithStatistics{
				UserProfile: models.UserProfile{
					UserID:      1,
					DisplayName: "UserOne",
				},
				Statistics: models.Statistics{
					GamesPlayed: 10,
				},
			},
		},
		{
			name: "profile does not exist",
			exisiting: []any{
				&models.UserStatistics{UserID: 2},
			},
			userID:   2,
			expected: nil,
		},
		{
			name: "statistics do not exist",
			exisiting: []any{
				&models.UserProfile{UserID: 3, DisplayName: "UserThree"},
			},
			userID:   3,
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

			if err := db.Insert(tt.exisiting...); err != nil {
				t.Fatalf("Failed to insert test data: %v", err)
			}

			profileWithStats := userRepository.GetUserProfileWithStatistics(tt.userID)
			if !reflect.DeepEqual(profileWithStats, tt.expected) {
				t.Fatalf("expected profile with statistics = %+v, got = %+v", tt.expected, profileWithStats)
			}
		})
	}
}

func TestPostgresUserRepository_UsernameExists(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		username       string
		expectedExists bool
	}{
		{
			name: "username exists",
			exisitingUsers: []any{
				&models.User{Username: "userone"},
				&models.User{Username: "usertwo"},
			},
			username:       "userone",
			expectedExists: true,
		},
		{
			name: "username does not exist",
			exisitingUsers: []any{
				&models.User{Username: "userone"},
			},
			username:       "usertwo",
			expectedExists: false,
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

			exists := userRepository.UsernameExists(tt.username)
			if exists != tt.expectedExists {
				t.Fatalf("expected exists = %v, got = %v", tt.expectedExists, exists)
			}
		})
	}
}

func TestPostgresUserRepository_UserWithIdExists(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		userID         int64
		expectedExists bool
	}{
		{
			name: "user with id exists",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
			},
			userID:         1,
			expectedExists: true,
		},
		{
			name: "user with id does not exist",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
			},
			userID:         999,
			expectedExists: false,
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

			exists := userRepository.UserWithIdExists(tt.userID)
			if exists != tt.expectedExists {
				t.Fatalf("expected exists = %v, got = %v", tt.expectedExists, exists)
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
