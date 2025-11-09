package repository

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
)

func Test_NewPostgresRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresRepository(&db)
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
	if repo.db != &db {
		t.Fatal("expected repository db to be set correctly")
	}

	if !db.TableExists(models.Profile{}) {
		t.Fatal("expected Profile table to be created")
	}

	var _ Repository = NewPostgresRepository(&db)
}

func TestPostgresRepository_GetProfile(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresRepository(&db)
	// Insert a test profile
	testProfile := models.Profile{UserID: 1, DisplayName: "testuser"}
	if err := db.Insert(&testProfile); err != nil {
		t.Fatalf("failed to insert test profile: %v", err)
	}

	profile, err := repo.GetProfile(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !reflect.DeepEqual(*profile, testProfile) {
		t.Errorf("expected profile %+v, got %+v", testProfile, *profile)
	}

	// Test non-existing profile
	profile, err = repo.GetProfile(999)
	if err != nil {
		t.Fatalf("expected no error for non-existing profile, got %v", err)
	}
	if profile != nil {
		t.Errorf("expected nil profile for non-existing userID, got %+v", *profile)
	}
}

func TestPostgresRepository_GetProfilesByUsername(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	repo := NewPostgresRepository(&db)

	// Insert test profiles
	profilesToInsert := []any{
		&models.Profile{UserID: 1, DisplayName: "alice"},
		&models.Profile{UserID: 2, DisplayName: "alicex"},
		&models.Profile{UserID: 3, DisplayName: "bob"},
	}
	if err := db.Insert(profilesToInsert...); err != nil {
		t.Fatalf("failed to insert test profile: %v", err)
	}

	profiles, err := repo.GetProfilesByName("alice")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedProfiles := []models.Profile{
		{UserID: 1, DisplayName: "alice"},
		{UserID: 2, DisplayName: "alicex"},
	}

	if !reflect.DeepEqual(profiles, expectedProfiles) {
		t.Errorf("expected profiles %+v, got %+v", expectedProfiles, profiles)
	}

	profiles, err = repo.GetProfilesByName("xxx")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if profiles == nil {
		t.Fatalf("expected empty slice, got nil")
	}
	if len(profiles) != 0 {
		t.Errorf("expected no profiles, got %+v", profiles)
	}

}
