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

			// Since we are only deleting one direction of the friendship,
			// we need to account for the remaining friendships in the other direction.
			expectedRemainingFriendships := 0
			for _, item := range tt.existing {
				if _, ok := item.(*models.Friendship); ok {
					if item.(*models.Friendship).UserID != tt.userId {
						expectedRemainingFriendships++
					}
				}
			}

			// Insert test data
			if err := db.Insert(tt.existing...); err != nil {
				t.Fatalf("failed to insert test data: %v", err)
			}

			if err := friendshipRepository.DeleteFriendshipsByUserId(tt.userId); err != nil {
				t.Fatalf("failed to delete friendships: %v", err)
			}

			// Verify friendships deleted
			var count int
			err := db.SelectOne(&count, "SELECT COUNT(*) FROM "+models.Friendship{}.TableName()+" WHERE user_id = $1", tt.userId)
			if err != nil {
				t.Fatalf("failed to count friendships: %v", err)
			}
			if count != 0 {
				t.Fatalf("expected no friendships to be found, got %d", count)
			}

			var countExistingFriendships int
			err = db.SelectOne(&countExistingFriendships, "SELECT COUNT(*) FROM "+models.Friendship{}.TableName())
			if err != nil {
				t.Fatalf("failed to count existing friendships: %v", err)
			}
			if countExistingFriendships != expectedRemainingFriendships {
				t.Fatalf("expected %d existing friendships, got %d", expectedRemainingFriendships, countExistingFriendships)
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

func TestPostgresFriendshipRepository_GetOutgoingFriendRequests(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	friendshipRepository := NewPostgresFriendRepository(&db)

	// Insert test data
	requests := []any{
		&models.FriendshipRequest{RequesterID: 1, AddresseeID: 2},
		&models.FriendshipRequest{RequesterID: 1, AddresseeID: 3},
		&models.FriendshipRequest{RequesterID: 2, AddresseeID: 1},
	}
	if err := db.Insert(requests...); err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	expectedAddressees := map[int64]bool{2: true, 3: true}

	outgoingRequests, err := friendshipRepository.GetOutgoingFriendRequests(1)
	if err != nil {
		t.Fatalf("failed to get outgoing friend requests: %v", err)
	}

	if len(outgoingRequests) != len(expectedAddressees) {
		t.Fatalf("expected %d outgoing friend requests, got %d", len(expectedAddressees), len(outgoingRequests))
	}

	for _, req := range outgoingRequests {
		if !expectedAddressees[req.AddresseeID] {
			t.Fatalf("unexpected addressee ID %d in outgoing requests", req.AddresseeID)
		}
	}
}

func TestPostgresFriendshipRepository_GetIncomingFriendRequests(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	friendshipRepository := NewPostgresFriendRepository(&db)

	// Insert test data
	requests := []any{
		&models.FriendshipRequest{RequesterID: 2, AddresseeID: 1},
		&models.FriendshipRequest{RequesterID: 3, AddresseeID: 1},
		&models.FriendshipRequest{RequesterID: 1, AddresseeID: 2},
	}
	if err := db.Insert(requests...); err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	expectedRequesters := map[int64]bool{2: true, 3: true}

	incomingRequests, err := friendshipRepository.GetIncomingFriendRequests(1)
	if err != nil {
		t.Fatalf("failed to get incoming friend requests: %v", err)
	}

	if len(incomingRequests) != len(expectedRequesters) {
		t.Fatalf("expected %d incoming friend requests, got %d", len(expectedRequesters), len(incomingRequests))
	}

	for _, req := range incomingRequests {
		if !expectedRequesters[req.RequesterID] {
			t.Fatalf("unexpected requester ID %d in incoming requests", req.RequesterID)
		}
	}
}
