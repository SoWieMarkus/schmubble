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
	if !db.TableExists(models.UserStatistics{}) {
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
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
			},
			userId:  1,
			wantErr: false,
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				// Will automatically assign ID 1
				&models.User{Username: "userone"},
				// Will automatically assign ID 2
				&models.User{Username: "usertwo"},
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

func TestPostgresUserRepository_GetUserByUsername(t *testing.T) {
	tests := []struct {
		name           string
		exisitingUsers []any
		username       string
		wantErr        bool
	}{
		{
			name: "user exists",
			exisitingUsers: []any{
				&models.User{Username: "userone"},
				&models.User{Username: "usertwo"},
			},
			username: "userone",
			wantErr:  false,
		},
		{
			name: "user does not exist",
			exisitingUsers: []any{
				&models.User{Username: "userone"},
			},
			username: "usertwo",
			wantErr:  true,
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

			if user.Username != tt.username {
				t.Fatalf("expected username = %v, got = %v", tt.username, user.Username)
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
				&models.UserStatistics{UserID: 1},
				&models.UserStatistics{UserID: 2},
			},
			userId:  1,
			wantErr: false,
		},
		{
			name: "statistics does not exist",
			exisitingStatistics: []any{
				&models.UserStatistics{UserID: 1},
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
		statistics     *models.UserStatistics
		expectedUserId int64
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
			expectedUserId: 3,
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
			expectedUserId: 3,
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
				if err := db.SelectOne(&userCount, "SELECT COUNT(*) FROM "+userTableName+" WHERE id = ?", tt.expectedUserId); err != nil {
					t.Errorf("failed to count users: %v", err)
				}
				if userCount > 0 {
					t.Errorf("User creation should have been rolled back")
				}

				var profileCount int
				if err := db.SelectOne(&profileCount, "SELECT COUNT(*) FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserId); err != nil {
					t.Errorf("failed to count profiles: %v", err)
				}
				if profileCount > 0 {
					t.Errorf("Profile creation should have been rolled back")
				}

				var statsCount int
				if err := db.SelectOne(&statsCount, "SELECT COUNT(*) FROM "+statsTableName+" WHERE user_id = ?", tt.expectedUserId); err != nil {
					t.Errorf("failed to count statistics: %v", err)
				}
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
			if err = db.SelectOne(&createdUser, "SELECT * FROM "+userTableName+" WHERE id = ?", tt.expectedUserId); err != nil {
				t.Errorf("Expected user to be created with id %v: %v", tt.expectedUserId, err)
			}
			if createdUser.Username != tt.user.Username {
				t.Errorf("Expected user username %v, got %v", tt.user.Username, createdUser.Username)
			}

			// Verify profile was created
			var createdProfile models.UserProfile
			if err = db.SelectOne(&createdProfile, "SELECT * FROM "+profileTableName+" WHERE user_id = ?", tt.expectedUserId); err != nil {
				t.Errorf("Expected profile to be created for user %v: %v", tt.expectedUserId, err)
			}
			if createdProfile.DisplayName != tt.profile.DisplayName {
				t.Errorf("Expected profile display_name %v, got %v", tt.profile.DisplayName, createdProfile.DisplayName)
			}

			// Verify statistics were created
			var createdStats models.UserStatistics
			if err = db.SelectOne(&createdStats, "SELECT * FROM "+statsTableName+" WHERE user_id = ?", tt.expectedUserId); err != nil {
				t.Errorf("Expected statistics to be created for user %v: %v", tt.expectedUserId, err)
			}
		})
	}
}

func TestPostgresUserRepository_GetUserProfileWithStatistics(t *testing.T) {
	tests := []struct {
		name      string
		exisiting []any
		userId    int64
		wantErr   bool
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
			userId:  1,
			wantErr: false,
		},
		{
			name: "profile does not exist",
			exisiting: []any{
				&models.UserStatistics{UserID: 2},
			},
			userId:  2,
			wantErr: true,
		},
		{
			name: "statistics do not exist",
			exisiting: []any{
				&models.UserProfile{UserID: 3, DisplayName: "UserThree"},
			},
			userId:  3,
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

			if err := db.Insert(tt.exisiting...); err != nil {
				t.Fatalf("Failed to insert test data: %v", err)
			}

			profileWithStats, err := userRepository.GetUserProfileWithStatistics(tt.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr = %v, got = %v", tt.wantErr, err)
			}
			if tt.wantErr && profileWithStats != nil {
				t.Fatalf("Expected to get nil profile with statistics, but got: %+v", profileWithStats)
			}
			if !tt.wantErr && profileWithStats == nil {
				t.Fatalf("Didn't expect nil profile with statistics, but got: %+v", profileWithStats)
			}

			if tt.wantErr {
				return
			}

			if profileWithStats.UserProfile.UserID != tt.userId {
				t.Fatalf("expected user_id = %v, got = %v", tt.userId, profileWithStats.UserProfile.UserID)
			}

			if profileWithStats.Statistics.GamesPlayed != 10 {
				t.Fatalf("expected GamesPlayed = %v, got = %v", 10, profileWithStats.Statistics.GamesPlayed)
			}
		})
	}
}
