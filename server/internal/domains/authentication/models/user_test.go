package models

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestUser_UniqueConstraint(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	user1 := User{
		ID:       1,
		Username: "testuser1",
		Password: "hashedpassword1",
		UserRole: UserRoleUser,
	}
	user2 := User{
		ID:       2,
		Username: "testuser1",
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
	_, err := db.Select(&results, "SELECT * FROM users WHERE username = ?", "testuser1")
	if err != nil {
		t.Fatalf("Failed to select users: %v", err)
	}
	for _, u := range results {
		t.Logf("User in database: ID=%d, Username=%s", u.ID, u.Username)
	}
}
