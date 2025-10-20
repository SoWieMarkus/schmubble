package repositories

import (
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
	if !db.TableExists(models.Statistics{}) {
		t.Fatalf("Expected Statistics table to be created")
	}
}

func TestPostgresUserRepository_GetUserById(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		userId         int64
		wantErr        bool
	}{
		{
			name: "user exists",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Email: "userone@example.com"},
				// Will automatically assign ID 2
				&models.User{Email: "usertwo@example.com"},
			},
			userId:  1,
			wantErr: false,
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Email: "userone@example.com"},
				// Will automatically assign ID 2
				&models.User{Email: "usertwo@example.com"},
			},
			userId:  999,
			wantErr: true,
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

			user, err := userRepository.GetUserById(tt.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, got = %v", tt.wantErr, err)
			}
			if tt.wantErr && user != nil {
				t.Fatalf("Expected to get nil user, but got: %+v", user)
			}
			if !tt.wantErr && user == nil {
				t.Fatalf("Didn't expect nil user, but got: %+v", user)
			}

			if tt.wantErr {
				return
			}

			if user.ID != tt.userId {
				t.Fatalf("expected user_id = %v, got = %v", tt.userId, user.ID)
			}
		})
	}
}

func TestPostgresUserRepository_GetUserByEmail(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		email          string
		wantErr        bool
	}{
		{
			name: "user exists",
			exisitingUsers: []any{
				&models.User{Email: "userone@example.com"},
				&models.User{Email: "usertwo@example.com"},
			},
			email:   "userone@example.com",
			wantErr: false,
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				&models.User{Email: "userone@example.com"},
			},
			email:   "usertwo@example.com",
			wantErr: true,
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

			user, err := userRepository.GetUserByEmail(tt.email)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, got = %v", tt.wantErr, err)
			}
			if tt.wantErr && user != nil {
				t.Fatalf("Expected to get nil user, but got: %+v", user)
			}
			if !tt.wantErr && user == nil {
				t.Fatalf("Didn't expect nil user, but got: %+v", user)
			}

			if tt.wantErr {
				return
			}

			if user.Email != tt.email {
				t.Fatalf("expected email = %v, got = %v", tt.email, user.Email)
			}
		})
	}
}

func TestPostgresUserRepository_GetProfileByUserId(t *testing.T) {
	tests := []struct {
		name              string
		exisitingProfiles []any
		userId            int64
		wantErr           bool
	}{
		{
			name: "profile exists",
			exisitingProfiles: []any{
				&models.UserProfile{UserID: 1, DisplayName: "UserOne"},
				&models.UserProfile{UserID: 2, DisplayName: "UserTwo"},
			},
			userId:  1,
			wantErr: false,
		},
		{
			name: "profile does not exist",
			exisitingProfiles: []any{
				&models.UserProfile{UserID: 1, DisplayName: "UserOne"},
			},
			userId:  2,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisitingProfiles...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			profile, err := userRepository.GetProfileByUserId(tt.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, got = %v", tt.wantErr, err)
			}
			if tt.wantErr && profile != nil {
				t.Fatalf("Expected to get nil profile, but got: %+v", profile)
			}
			if !tt.wantErr && profile == nil {
				t.Fatalf("Didn't expect nil profile, but got: %+v", profile)
			}

			if tt.wantErr {
				return
			}

			if profile.UserID != tt.userId {
				t.Fatalf("expected user_id = %v, got = %v", tt.userId, profile.UserID)
			}
		})
	}
}

func TestPostgresUserRepository_GetStatisticsByUserId(t *testing.T) {
	tests := []struct {
		name                string
		exisitingStatistics []any
		userId              int64
		wantErr             bool
	}{
		{
			name: "statistics exists",
			exisitingStatistics: []any{
				&models.Statistics{UserID: 1},
				&models.Statistics{UserID: 2},
			},
			userId:  1,
			wantErr: false,
		},
		{
			name: "statistics does not exist",
			exisitingStatistics: []any{
				&models.Statistics{UserID: 1},
			},
			userId:  2,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			userRepository := NewPostgresUserRepository(&db)

			if err := db.Insert(tt.exisitingStatistics...); err != nil {
				t.Fatalf("Failed to insert test users: %v", err)
			}

			stats, err := userRepository.GetStatisticsByUserId(tt.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, got = %v", tt.wantErr, err)
			}
			if tt.wantErr && stats != nil {
				t.Fatalf("Expected to get nil statistics, but got: %+v", stats)
			}
			if !tt.wantErr && stats == nil {
				t.Fatalf("Didn't expect nil statistics, but got: %+v", stats)
			}

			if tt.wantErr {
				return
			}

			if stats.UserID != tt.userId {
				t.Fatalf("expected user_id = %v, got = %v", tt.userId, stats.UserID)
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
		statistics     *models.Statistics
		expectedUserId int64
		wantErr        bool
	}{
		{
			name: "Valid user",
			exisiting: []any{
				// Will automatically assign ID 1
				&models.User{Email: "userone@example.com"},
				// Will automatically assign ID 2
				&models.User{Email: "usertwo@example.com"},
			},
			user:           &models.User{Email: "newuser@example.com"},
			profile:        &models.UserProfile{DisplayName: "New User"},
			statistics:     &models.Statistics{},
			expectedUserId: 3,
			wantErr:        false,
		},
		{
			name: "User with existing email exists",
			exisiting: []any{
				// Will automatically assign ID 1
				&models.User{Email: "userone@example.com"},
				// Will automatically assign ID 2
				&models.User{Email: "usertwo@example.com"},
			},
			user:           &models.User{Email: "userone@example.com"},
			profile:        &models.UserProfile{DisplayName: "User One"},
			statistics:     &models.Statistics{},
			expectedUserId: 3,
			wantErr:        true,
		},
		{
			name:       "Pass nil as user",
			exisiting:  []any{},
			user:       nil,
			profile:    &models.UserProfile{DisplayName: "User One"},
			statistics: &models.Statistics{},
			wantErr:    true,
		},
		{
			name:       "Pass nil as profile",
			exisiting:  []any{},
			user:       &models.User{Email: "userone@example.com"},
			profile:    nil,
			statistics: &models.Statistics{},
			wantErr:    true,
		},
		{
			name:       "Pass nil as statistics",
			exisiting:  []any{},
			user:       &models.User{Email: "userone@example.com"},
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
			statsTableName := models.Statistics{}.TableName()

			if tt.wantErr {
				// Validate rollback of transaction
				var userCount int
				db.SelectOne(&userCount, "SELECT COUNT(*) FROM "+userTableName+" WHERE id = ?", tt.expectedUserId)
				if userCount > 0 {
					t.Errorf("User creation should have been rolled back")
				}

				var profileCount int
				db.SelectOne(&profileCount, "SELECT COUNT(*) FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserId)
				if profileCount > 0 {
					t.Errorf("Profile creation should have been rolled back")
				}

				var statsCount int
				db.SelectOne(&statsCount, "SELECT COUNT(*) FROM "+statsTableName+" WHERE user_id = ?", tt.expectedUserId)
				if statsCount > 0 {
					t.Errorf("Statistics creation should have been rolled back")
				}
				return
			}

			if tt.user.ID != tt.expectedUserId {
				t.Errorf("expected user_id = %v, got = %v", tt.expectedUserId, tt.user.ID)
			}

			// Validate user created
			var createdUser models.User
			err = db.SelectOne(&createdUser, "SELECT * FROM "+userTableName+" WHERE id = ?", tt.expectedUserId)
			if err != nil {
				t.Errorf("Expected user to be created with id %v: %v", tt.expectedUserId, err)
			}
			if createdUser.Email != tt.user.Email {
				t.Errorf("Expected user email %v, got %v", tt.user.Email, createdUser.Email)
			}

			// Verify profile was created
			var createdProfile models.UserProfile
			err = db.SelectOne(&createdProfile, "SELECT * FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserId)
			if err != nil {
				t.Errorf("Expected profile to be created for user %v: %v", tt.expectedUserId, err)
			}
			if createdProfile.DisplayName != tt.profile.DisplayName {
				t.Errorf("Expected profile display_name %v, got %v", tt.profile.DisplayName, createdProfile.DisplayName)
			}

			// Verify statistics were created
			var createdStats models.Statistics
			err = db.SelectOne(&createdStats, "SELECT * FROM "+statsTableName+" WHERE user_id = ?", tt.expectedUserId)
			if err != nil {
				t.Errorf("Expected statistics to be created for user %v: %v", tt.expectedUserId, err)
			}
		})
	}
}
