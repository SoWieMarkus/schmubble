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
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := NewPostgresUserRepository(&db)

	// Insert test users
	users := []any{
		&models.User{ID: 1, Email: "userone@example.com"},
		&models.User{ID: 2, Email: "usertwo@example.com"},
	}
	if err := db.Insert(users...); err != nil {
		t.Fatalf("Failed to insert test users: %v", err)
	}
	// Valid user ID
	user, err := userRepository.GetUserById(1)
	if err != nil {
		t.Fatalf("Failed to find user by ID: %v", err)
	}
	if user == nil {
		t.Fatalf("Expected to find user, but got nil")
	}
	if user.ID != 1 || user.Email != "userone@example.com" {
		t.Fatalf("User data does not match expected values")
	}
	// Invalid user ID
	user, err = userRepository.GetUserById(999)
	if err == nil {
		t.Fatalf("Expected error for non-existing user ID, but got nil")
	}
	if user != nil {
		t.Fatalf("Expected nil for non-existing user ID, but got: %+v", user)
	}
}

func TestPostgresUserRepository_GetUserByEmail(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := NewPostgresUserRepository(&db)

	// Insert test users
	users := []any{
		&models.User{ID: 1, Email: "userone@example.com"},
		&models.User{ID: 2, Email: "usertwo@example.com"},
	}
	if err := db.Insert(users...); err != nil {
		t.Fatalf("Failed to insert test users: %v", err)
	}
	// Valid email
	user, err := userRepository.GetUserByEmail("userone@example.com")
	if err != nil {
		t.Fatalf("Failed to find user by email: %v", err)
	}
	if user == nil {
		t.Fatalf("Expected to find user, but got nil")
	}
	if user.ID != 1 || user.Email != "userone@example.com" {
		t.Fatalf("User data does not match expected values")
	}
	// Invalid email
	user, err = userRepository.GetUserByEmail("nonexistent@example.com")
	if err == nil {
		t.Fatalf("Expected error for non-existing email, but got nil")
	}
	if user != nil {
		t.Fatalf("Expected nil for non-existing email, but got: %+v", user)
	}
}

func TestPostgresUserRepository_GetProfileByUserId(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := NewPostgresUserRepository(&db)

	// Insert test user profiles
	profiles := []any{
		&models.UserProfile{UserID: 1, DisplayName: "UserOne"},
		&models.UserProfile{UserID: 2, DisplayName: "UserTwo"},
	}
	if err := db.Insert(profiles...); err != nil {
		t.Fatalf("Failed to insert test user profiles: %v", err)
	}
	// Valid user ID
	profile, err := userRepository.GetProfileByUserId(1)
	if err != nil {
		t.Fatalf("Failed to find profile by user ID: %v", err)
	}
	if profile == nil {
		t.Fatalf("Expected to find profile, but got nil")
	}
	if profile.UserID != 1 || profile.DisplayName != "UserOne" {
		t.Fatalf("Profile data does not match expected values")
	}
	// Invalid user ID
	profile, err = userRepository.GetProfileByUserId(999)
	if err == nil {
		t.Fatalf("Expected error for non-existing user ID, but got nil")
	}
	if profile != nil {
		t.Fatalf("Expected nil for non-existing user ID, but got: %+v", profile)
	}
}

func TestPostgresUserRepository_CreateUser(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := NewPostgresUserRepository(&db)

	user := &models.User{
		Email:    "newuser@example.com",
		Password: "StrongPass1!",
		UserRole: models.UserRoleAdmin,
	}

	profile := &models.UserProfile{
		DisplayName: "New User",
		Elo:         500,
	}

	statistics := &models.Statistics{}

	err := userRepository.CreateUser(user, profile, statistics)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	if user.ID == 0 {
		t.Fatalf("Expected user ID to be set after creation")
	}

	// Verify user was created
	var createdUser models.User
	err = db.SelectOne(&createdUser, "SELECT * FROM "+models.User{}.TableName()+" WHERE id = $1", user.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve created user (id %d): %v", user.ID, err)
	}
	if createdUser.Email != user.Email {
		t.Fatalf("Created user email does not match: got %s, want %s", createdUser.Email, user.Email)
	}

	// Verify profile was created
	var createdProfile models.UserProfile
	err = db.SelectOne(&createdProfile, "SELECT * FROM "+models.UserProfile{}.TableName()+" WHERE user_id = $1", user.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve created profile (userid %d): %v", user.ID, err)
	}
	if createdProfile.DisplayName != profile.DisplayName {
		t.Fatalf("Created profile display name does not match: got %s, want %s", createdProfile.DisplayName, profile.DisplayName)
	}

	// Verify statistics was created
	var createdStatistics models.Statistics
	err = db.SelectOne(&createdStatistics, "SELECT * FROM "+models.Statistics{}.TableName()+" WHERE user_id = $1", user.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve created statistics (userid %d): %v", user.ID, err)
	}
	if createdStatistics.UserID != user.ID {
		t.Fatalf("Created statistics user ID does not match: got %d, want %d", createdStatistics.UserID, user.ID)
	}
}

func TestPostgresUserRepository_DeleteUser(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := NewPostgresUserRepository(&db)

	// Insert a test user
	user := &models.User{
		Email:    "deleteuser@example.com",
		Password: "StrongPass1!",
		UserRole: models.UserRoleAdmin,
	}
	if err := db.Insert(user); err != nil {
		t.Fatalf("Failed to insert test user: %v", err)
	}

	profile := &models.UserProfile{
		UserID:      user.ID,
		DisplayName: "Delete User",
	}
	if err := db.Insert(profile); err != nil {
		t.Fatalf("Failed to insert test user profile: %v", err)
	}

	statistics := &models.Statistics{
		UserID: user.ID,
	}
	if err := db.Insert(statistics); err != nil {
		t.Fatalf("Failed to insert test user statistics: %v", err)
	}

	// Delete the user
	if err := userRepository.DeleteUser(user.ID); err != nil {
		t.Fatalf("Failed to delete user: %v", err)
	}

	// Verify user was soft deleted
	var deletedUser models.User
	err := db.SelectOne(&deletedUser, "SELECT * FROM "+models.User{}.TableName()+" WHERE id = $1", user.ID)
	if err != nil {
		t.Fatalf("Expected user to be soft deleted, but got: %+v", deletedUser)
	}
	if !deletedUser.Deleted {
		t.Fatalf("Expected user Deleted flag to be true")
	}
	if deletedUser.Password != "" {
		t.Fatalf("Expected user Password to be cleared")
	}
	if deletedUser.Email != "" {
		t.Fatalf("Expected user Email to be cleared")
	}

	// Verify profile was deleted
	var deletedProfile models.UserProfile
	err = db.SelectOne(&deletedProfile, "SELECT * FROM "+models.UserProfile{}.TableName()+" WHERE user_id = $1", user.ID)
	if err == nil {
		t.Fatalf("Expected profile to be deleted, but got: %+v", deletedProfile)
	}

	// Verify statistics was deleted
	var deletedStatistics models.Statistics
	err = db.SelectOne(&deletedStatistics, "SELECT * FROM "+models.Statistics{}.TableName()+" WHERE user_id = $1", user.ID)
	if err == nil {
		t.Fatalf("Expected statistics to be deleted, but got: %+v", deletedStatistics)
	}
}
