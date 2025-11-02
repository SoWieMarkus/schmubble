package repository

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/models"
	profile "github.com/SoWieMarkus/schmubble/server/internal/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresRepository_NewPostgresRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	authRepository := NewPostgresRepository(&db)
	if authRepository == nil {
		t.Fatalf("Expected NewPostgresRepository to return a non-nil repository")
	}

	if authRepository.db != &db {
		t.Fatalf("Expected repository db to be set correctly")
	}

	if !db.TableExists(models.User{}) {
		t.Fatalf("Expected User table to be created")
	}
	if !db.TableExists(profile.Profile{}) {
		t.Fatalf("Expected Profile table to be created")
	}
}

func TestPostgresRepository_GetUserById(t *testing.T) {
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

			authRepository := NewPostgresRepository(&db)

			if err := db.Insert(tt.exisitingUsers...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			user, err := authRepository.GetUserById(tt.userID)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if !reflect.DeepEqual(user, tt.expectedUser) {
				t.Fatalf("expected user = %+v, got = %+v", tt.expectedUser, user)
			}
		})
	}
}

func TestPostgresRepository_GetUserByUsername(t *testing.T) {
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

			authRepository := NewPostgresRepository(&db)

			if err := db.Insert(tt.exisitingUsers...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			user, err := authRepository.GetUserByUsername(tt.username)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if !reflect.DeepEqual(user, tt.expected) {
				t.Fatalf("expected user = %+v, got = %+v", tt.expected, user)
			}
		})
	}
}

func TestPostgresRepository_CreateUser(t *testing.T) {
	tests := []struct {
		name           string
		exisiting      []any
		user           *models.User
		profile        *profile.Profile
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
			profile:        &profile.Profile{DisplayName: "New User"},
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
			profile:        &profile.Profile{DisplayName: "User One"},
			expectedUserID: 3,
			wantErr:        true,
		},
		{
			name:      "Pass nil as user",
			exisiting: []any{},
			user:      nil,
			profile:   &profile.Profile{DisplayName: "User One"},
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

			authRepository := NewPostgresRepository(&db)

			if err := db.Insert(tt.exisiting...); err != nil {
				t.Fatalf("failed to insert seeting data: %v", err)
			}

			err := authRepository.CreateUser(tt.user, tt.profile)
			if (err != nil) != tt.wantErr {
				t.Fatalf("failed to create user: %v", err)
			}

			userTableName := models.User{}.TableName()
			profileTableName := profile.Profile{}.TableName()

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
			var createdProfile profile.Profile
			if err = db.SelectOne(&createdProfile, "SELECT * FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserID); err != nil {
				t.Errorf("Expected profile to be created for user %v: %v", tt.expectedUserID, err)
			}
			if createdProfile.DisplayName != tt.profile.DisplayName {
				t.Errorf("Expected profile display_name %v, got %v", tt.profile.DisplayName, createdProfile.DisplayName)
			}
		})
	}
}
