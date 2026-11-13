// Package storetest provides real SQLite databases for tests. Every call gets
// its own file in a temp directory, so tests are isolated and can run in
// parallel with nothing to set up.
package storetest

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/SoWieMarkus/schmubble/new/internal/platform/store"
)

// New opens a fresh, fully migrated database.
func New(t *testing.T) *store.Store {
	t.Helper()
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return store.NewStore(db)
}

// User creates a user. The password hash is a placeholder, use the auth
// service when a test needs to log in.
func User(t *testing.T, s *store.Store, name string) store.User {
	t.Helper()
	user, err := s.CreateUser(context.Background(), store.CreateUserParams{
		Username:     name,
		DisplayName:  name,
		PasswordHash: "test",
		Locale:       "en",
	})
	if err != nil {
		t.Fatalf("create user %s: %v", name, err)
	}
	return user
}
