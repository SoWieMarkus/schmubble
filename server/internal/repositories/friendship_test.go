package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresFriendshipRepository_NewPostgresFriendshipRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresFriendRepository(&db)
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
	if repo.db != &db {
		t.Fatal("expected repository db to be set correctly")
	}

	if !db.TableExists(models.Friendship{}) {
		t.Fatal("expected friendships table to be created")
	}
	if !db.TableExists(models.FriendshipRequest{}) {
		t.Fatal("expected friendship_requests table to be created")
	}
}

func TestPostgresFriendshipRepository_DeleteFriendshipsByUserId(t *testing.T) {
	tests := []struct {
		name     string
		existing []any
		userId   int64
	}{
		{
			name: "Delete friendships and requests for user",
			existing: []any{
				&models.Friendship{UserID: 1, FriendID: 2},
				&models.Friendship{UserID: 3, FriendID: 1},
				&models.FriendshipRequest{RequesterID: 1, AddresseeID: 3},
				&models.FriendshipRequest{RequesterID: 4, AddresseeID: 1},
			},
			userId: 1,
		},
		{
			name: "No friendships or requests for user",
			existing: []any{
				&models.Friendship{UserID: 2, FriendID: 3},
				&models.FriendshipRequest{RequesterID: 4, AddresseeID: 5},
			},
			userId: 1,
		},
		{
			name:     "No existing friendships or requests",
			existing: []any{},
			userId:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()
			friendshipRepository := NewPostgresFriendRepository(&db)

			// Insert test data
			if err := db.Insert(tt.existing...); err != nil {
				t.Fatalf("failed to insert test data: %v", err)
			}

			if err := friendshipRepository.DeleteFriendshipsByUserId(tt.userId); err != nil {
				t.Fatalf("failed to delete friendships: %v", err)
			}

			// Verify friendships deleted
			var count int
			err := db.SelectOne(&count, "SELECT COUNT(*) FROM "+models.Friendship{}.TableName()+" WHERE user_id = $1 OR friend_id = $1", tt.userId)
			if err != nil {
				t.Fatalf("failed to count friendships: %v", err)
			}
			if count != 0 {
				t.Fatalf("expected no friendships to be found, got %d", count)
			}

			// Verify friendship requests deleted
			err = db.SelectOne(&count, "SELECT COUNT(*) FROM "+models.FriendshipRequest{}.TableName()+" WHERE requester_id = $1 OR addressee_id = $1", tt.userId)
			if err != nil {
				t.Fatalf("failed to count friendship requests: %v", err)
			}
			if count != 0 {
				t.Fatalf("expected no friendship requests to be found, got %d", count)
			}
		})
	}
}
