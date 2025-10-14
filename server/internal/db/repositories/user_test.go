package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresUserRepository_Create(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	expectedUser := &models.User{
		ID:       1,
		Username: "username",
		Email:    "email",
		Password: "password",
		UserRole: models.UserRoleUser,
	}

	userRepo := NewPostgresUserRepository(&db)
	if err := db.CreateTable(db.AddTable(models.User{})); err != nil {
		t.Fatalf("failed to create existing table: %v", err)
	}

	// Create the user
	user, err := userRepo.Create(
		expectedUser.Username,
		expectedUser.Email,
		expectedUser.Password,
		expectedUser.UserRole,
	)
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user.ID != expectedUser.ID {
		t.Errorf("expected user ID %d, but got %d", expectedUser.ID, user.ID)
	}
	if user.Username != expectedUser.Username {
		t.Errorf("expected username %s, but got %s", expectedUser.Username, user.Username)
	}
	if user.Email != expectedUser.Email {
		t.Errorf("expected email %s, but got %s", expectedUser.Email, user.Email)
	}
	if user.Password != expectedUser.Password {
		t.Errorf("expected password %s, but got %s", expectedUser.Password, user.Password)
	}
	if user.UserRole != expectedUser.UserRole {
		t.Errorf("expected user role %s, but got %s", expectedUser.UserRole, user.UserRole)
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set, but it is zero")
	}

	// Verify user is actually in the database
	var retrievedUser *models.User
	err = db.SelectOne(&retrievedUser, "SELECT * FROM "+models.User{}.TableName()+" WHERE id = $1", 1)
	if err != nil {
		t.Fatalf("failed to retrieve user from database: %v", err)
	}

	if retrievedUser.ID != expectedUser.ID {
		t.Errorf("expected user ID %d, but got %d", expectedUser.ID, retrievedUser.ID)
	}
	if retrievedUser.Username != expectedUser.Username {
		t.Errorf("expected username %s, but got %s", expectedUser.Username, retrievedUser.Username)
	}
	if retrievedUser.Email != expectedUser.Email {
		t.Errorf("expected email %s, but got %s", expectedUser.Email, retrievedUser.Email)
	}
	if retrievedUser.Password != expectedUser.Password {
		t.Errorf("expected password %s, but got %s", expectedUser.Password, retrievedUser.Password)
	}
	if retrievedUser.UserRole != expectedUser.UserRole {
		t.Errorf("expected user role %s, but got %s", expectedUser.UserRole, retrievedUser.UserRole)
	}

}
