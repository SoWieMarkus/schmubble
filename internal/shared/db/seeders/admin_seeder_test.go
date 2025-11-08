package seeders

import (
	"context"
	"reflect"
	"testing"

	authModels "github.com/SoWieMarkus/schmubble/internal/server/domains/authentication/models"
	profileModels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
)

func Test_NewAdminSeeder(t *testing.T) {
	adminConfig := &config.AdminConfig{
		AdminUsername: "admin",
		AdminPassword: "password123",
	}
	seeder := NewAdminSeeder(adminConfig)
	if seeder == nil {
		t.Fatalf("Expected non-nil AdminSeeder")
	}

	if !reflect.DeepEqual(seeder.config, adminConfig) {
		t.Errorf("Expected config %+v but got %+v", adminConfig, seeder.config)
	}

	var _ db.Seeder = seeder
}

type mockHasher struct{}

func (m *mockHasher) Hash(password string) (*string, error) {
	hashed := "hashed_" + password
	return &hashed, nil
}

func (m *mockHasher) Compare(hashedPassword, password string) bool {
	return hashedPassword == "hashed_"+password
}

func TestAdminSeeder_Seed(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	if err := db.CreateTable(
		db.AddTable(authModels.User{}),
		db.AddTable(profileModels.Profile{}),
	); err != nil {
		t.Fatalf("Failed to create tables: %v", err)
	}

	adminConfig := &config.AdminConfig{
		AdminUsername: "admin",
		AdminPassword: "password123",
	}
	seeder := AdminSeeder{
		config: adminConfig,
		hasher: &mockHasher{},
	}

	err := seeder.Seed(context.Background(), &db)
	if err != nil {
		t.Fatalf("Expected no error during seeding, got %v", err)
	}

	// Verify that the admin user was created
	var user authModels.User
	err = db.SelectOne(&user, "SELECT * FROM "+authModels.User{}.TableName()+" WHERE username = $1", adminConfig.AdminUsername)
	if err != nil {
		t.Fatalf("Failed to query database: %v", err)
	}
	expextedUser := authModels.User{
		ID:        user.ID,
		Username:  adminConfig.AdminUsername,
		Password:  "hashed_" + adminConfig.AdminPassword,
		UserRole:  authModels.UserRoleAdmin,
		CreatedAt: user.CreatedAt,
	}
	if !reflect.DeepEqual(user, expextedUser) {
		t.Errorf("Expected user %+v but got %+v", expextedUser, user)
	}

	if seeder.Seed(context.Background(), &db) != nil {
		t.Errorf("Expected no error when seeding existing admin user, got %v", err)
	}
}
