package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestUser_JsonMarshaling(t *testing.T) {
	user := User{
		ID:             1,
		Email:          "test@example.com",
		Password:       "hashedpassword",
		CreatedAt:      time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		UserRole:       UserRoleUser,
		EmailConfirmed: true,
	}

	marshaled, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("Failed to marshal User: %v", err)
	}

	expectedJSON := `{"id":1,"createdAt":"2024-01-01T12:00:00Z","userRole":"user"}`
	if string(marshaled) != expectedJSON {
		t.Errorf("Unexpected JSON output: got %q, want %q", marshaled, expectedJSON)
	}
}

func TestUser_UniqueEmailConstraint(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	user1 := User{
		ID:       1,
		Email:    "test@example.com",
		Password: "hashedpassword1",
		UserRole: UserRoleUser,
	}
	user2 := User{
		ID:       2,
		Email:    "test@example.com",
		Password: "hashedpassword2",
		UserRole: UserRoleUser,
	}

	if err := db.CreateTable(
		db.AddTable(User{}),
	); err != nil {
		t.Fatalf("Failed to create User table: %v", err)
	}

	if err := db.Insert(&user1); err != nil {
		t.Fatalf("Failed to insert first user: %v", err)
	}
	if err := db.Insert(&user2); err == nil {
		t.Errorf("Expected error inserting duplicate user, got nil")
	}

	var results []User
	_, err := db.DbMap.Select(&results, "SELECT * FROM users WHERE email = ?", "test@example.com")
	if err != nil {
		t.Fatalf("Failed to select users: %v", err)
	}
	for _, u := range results {
		t.Logf("User in database: ID=%d, Email=%s", u.ID, u.Email)
	}

}
