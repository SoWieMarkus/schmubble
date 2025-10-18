package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresUserRepository_FindById(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	userRepository := NewPostgresUserRepository(&db)

	// Insert test users
	users := []any{
		&models.User{ID: 1, Username: "UserOne", Email: "userone@example.com"},
		&models.User{ID: 2, Username: "UserTwo", Email: "usertwo@example.com"},
	}
	if err := db.Insert(users...); err != nil {
		t.Fatalf("Failed to insert test users: %v", err)
	}
	// Valid user ID
	user, err := userRepository.FindById(1)
	if err != nil {
		t.Fatalf("Failed to find user by ID: %v", err)
	}
	if user == nil {
		t.Fatalf("Expected to find user, but got nil")
	}
	if user.ID != 1 || user.Username != "UserOne" || user.Email != "userone@example.com" {
		t.Fatalf("User data does not match expected values")
	}
	// Invalid user ID
	user, err = userRepository.FindById(999)
	if err == nil {
		t.Fatalf("Expected error for non-existing user ID, but got nil")
	}
	if user != nil {
		t.Fatalf("Expected nil for non-existing user ID, but got: %+v", user)
	}
}
