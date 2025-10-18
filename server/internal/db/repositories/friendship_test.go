package repositories

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresFriendshipRepository_GetFriendsOfUser(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	friendshipRepo := NewPostgresFriendshipRepository(&db)

	// Insert test friendships
	friendships := []any{
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 1, AddresseeID: 3, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 2, AddresseeID: 3, Status: models.FriendshipStatusAccepted},
		// Not accepted friendships
		&models.Friendship{RequesterID: 1, AddresseeID: 4, Status: models.FriendshipStatusIgnored},
		&models.Friendship{RequesterID: 1, AddresseeID: 6, Status: models.FriendshipStatusPending},
	}
	if err := db.Insert(friendships...); err != nil {
		t.Fatalf("failed to insert test friendships: %v", err)
	}

	// Retrieve friends of user with ID 1
	friends, err := friendshipRepo.GetFriendsOfUser(1)
	if err != nil {
		t.Fatalf("failed to get friends of user: %v", err)
	}
	if len(friends) != 2 {
		t.Fatalf("expected 2 friends, but got %d for user 1", len(friends))
	}

	// Check friendship details
	if friends[0].RequesterID != 1 || friends[0].AddresseeID != 2 {
		t.Fatalf("expected friendship (1, 2), but got: %v", friends[0])
	}
	if friends[1].RequesterID != 1 || friends[1].AddresseeID != 3 {
		t.Fatalf("expected friendship (1, 3), but got: %v", friends[1])
	}

	// Retrieve friends of user with ID 2
	friends, err = friendshipRepo.GetFriendsOfUser(2)
	if err != nil {
		t.Fatalf("failed to get friends of user: %v", err)
	}
	if len(friends) != 2 {
		t.Fatalf("expected 2 friends, but got %d for user 2", len(friends))
	}
	// Check friendship details
	if friends[0].RequesterID != 1 || friends[0].AddresseeID != 2 {
		t.Fatalf("expected friendship (2, 1), but got: %v", friends[0])
	}
	if friends[1].RequesterID != 2 || friends[1].AddresseeID != 3 {
		t.Fatalf("expected friendship (2, 3), but got: %v", friends[1])
	}

	// Retrieve friends of user with ID 3
	friends, err = friendshipRepo.GetFriendsOfUser(3)
	if err != nil {
		t.Fatalf("failed to get friends of user: %v", err)
	}
	if len(friends) != 2 {
		t.Fatalf("expected 2 friends, but got %d for user 3", len(friends))
	}
	// Check friendship details
	if friends[0].RequesterID != 1 || friends[0].AddresseeID != 3 {
		t.Fatalf("expected friendship (3, 1), but got: %v", friends[0])
	}
	if friends[1].RequesterID != 2 || friends[1].AddresseeID != 3 {
		t.Fatalf("expected friendship (3, 2), but got: %v", friends[1])
	}

	// Retrieve friends of user with no friends
	friends, err = friendshipRepo.GetFriendsOfUser(999)
	if err != nil {
		t.Fatalf("failed to get friends of user: %v", err)
	}
	if len(friends) != 0 {
		t.Fatalf("expected 0 friends, but got %d", len(friends))
	}
}

func TestPostgresFriendshipRepository_GetIncomingFriendRequests(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	friendshipRepo := NewPostgresFriendshipRepository(&db)

	// Insert test friendships
	friendships := []any{
		&models.Friendship{RequesterID: 2, AddresseeID: 1, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 3, AddresseeID: 1, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 4, AddresseeID: 1, Status: models.FriendshipStatusAccepted},
		// Outgoing request
		&models.Friendship{RequesterID: 1, AddresseeID: 6, Status: models.FriendshipStatusPending},
	}
	if err := db.Insert(friendships...); err != nil {
		t.Fatalf("failed to insert test friendships: %v", err)
	}

	// Retrieve incoming friend requests for user with ID 1
	requests, err := friendshipRepo.GetIncomingFriendRequests(1)
	if err != nil {
		t.Fatalf("failed to get incoming friend requests: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 incoming friend requests, but got %d", len(requests))
	}

	// Check friend request details
	if requests[0].RequesterID != 2 || requests[0].AddresseeID != 1 {
		t.Fatalf("expected friend request (2, 1), but got: %v", requests[0])
	}
	if requests[1].RequesterID != 3 || requests[1].AddresseeID != 1 {
		t.Fatalf("expected friend request (3, 1), but got: %v", requests[1])
	}

	// Retrieve incoming friend requests for user with no requests
	requests, err = friendshipRepo.GetIncomingFriendRequests(999)
	if err != nil {
		t.Fatalf("failed to get incoming friend requests: %v", err)
	}
	if len(requests) != 0 {
		t.Fatalf("expected 0 incoming friend requests, but got %d", len(requests))
	}
}

func TestPostgresFriendshipRepository_GetOutgoingFriendRequests(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	friendshipRepo := NewPostgresFriendshipRepository(&db)

	// Insert test friendships
	friendships := []any{
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 1, AddresseeID: 3, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 1, AddresseeID: 4, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 5, AddresseeID: 1, Status: models.FriendshipStatusPending},
	}
	if err := db.Insert(friendships...); err != nil {
		t.Fatalf("failed to insert test friendships: %v", err)
	}

	// Retrieve outgoing friend requests for user with ID 1
	requests, err := friendshipRepo.GetOutgoingFriendRequests(1)
	if err != nil {
		t.Fatalf("failed to get outgoing friend requests: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 outgoing friend requests, but got %d", len(requests))
	}

	// Check friend request details
	if requests[0].RequesterID != 1 || requests[0].AddresseeID != 2 {
		t.Fatalf("expected friend request (1, 2), but got: %v", requests[0])
	}
	if requests[1].RequesterID != 1 || requests[1].AddresseeID != 3 {
		t.Fatalf("expected friend request (1, 3), but got: %v", requests[1])
	}

	// Retrieve outgoing friend requests for user with no requests
	requests, err = friendshipRepo.GetOutgoingFriendRequests(999)
	if err != nil {
		t.Fatalf("failed to get outgoing friend requests: %v", err)
	}
	if len(requests) != 0 {
		t.Fatalf("expected 0 outgoing friend requests, but got %d", len(requests))
	}
}

func TestPostgresFriendshipRepository_FindBetweenUsers(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	friendshipRepo := NewPostgresFriendshipRepository(&db)

	// Insert test friendships
	friendships := []any{
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 2, AddresseeID: 3, Status: models.FriendshipStatusPending},
	}
	if err := db.Insert(friendships...); err != nil {
		t.Fatalf("failed to insert test friendships: %v", err)
	}

	// Test existing friendship
	friendship, err := friendshipRepo.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship between users: %v", err)
	}
	if friendship == nil {
		t.Fatal("expected to find friendship, but got nil")
	}
	if friendship.RequesterID != 1 || friendship.AddresseeID != 2 {
		t.Fatalf("expected friendship (1, 2), but got: %v", friendship)
	}

	reversedFriendship, err := friendshipRepo.FindBetweenUsers(2, 1)
	if err != nil {
		t.Fatalf("failed to find friendship between users in reverse order: %v", err)
	}
	if reversedFriendship == nil {
		t.Fatal("expected to find friendship in reverse order, but got nil")
	}
	if !reflect.DeepEqual(reversedFriendship, friendship) {
		t.Fatalf("expected same friendship for reversed users, but got: %v and %v", friendship, reversedFriendship)
	}

	// Test non-existing friendship
	friendship, err = friendshipRepo.FindBetweenUsers(1, 3)
	if err != nil {
		t.Fatalf("failed to find friendship between users: %v", err)
	}
	if friendship != nil {
		t.Fatalf("expected nil for non-existing friendship, but got: %v", friendship)
	}
}

func TestPostgresFriendshipRepository_DeleteByUserIDs(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	friendshipRepo := NewPostgresFriendshipRepository(&db)

	// Insert test friendship
	friendships := []any{
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 2, AddresseeID: 3, Status: models.FriendshipStatusPending},
	}
	if err := db.Insert(friendships...); err != nil {
		t.Fatalf("failed to insert test friendships: %v", err)
	}

	// Delete the friendship
	countFirst, err := friendshipRepo.DeleteByUserIDs(1, 2)
	if err != nil {
		t.Fatalf("failed to delete friendship: %v", err)
	}
	if countFirst != 1 {
		t.Fatalf("expected 1 row affected for deletion, but got: %d", countFirst)
	}

	// Verify deletion
	deletedFriendship, err := friendshipRepo.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship after deletion: %v", err)
	}
	if deletedFriendship != nil {
		t.Fatalf("expected friendship to be deleted, but found: %v", deletedFriendship)
	}

	// Test deletion in reverse order
	countSecond, err := friendshipRepo.DeleteByUserIDs(3, 2)
	if err != nil {
		t.Fatalf("failed to delete friendship in reverse order: %v", err)
	}
	if countSecond != 1 {
		t.Fatalf("expected 1 row affected for deletion in reverse order, but got: %d", countSecond)
	}

	deletedFriendship, err = friendshipRepo.FindBetweenUsers(2, 3)
	if err != nil {
		t.Fatalf("failed to find friendship after deletion in reverse order: %v", err)
	}
	if deletedFriendship != nil {
		t.Fatalf("expected friendship to be deleted in reverse order, but found: %v", deletedFriendship)
	}

	// Attempt to delete a non-existing friendship
	countThird, err := friendshipRepo.DeleteByUserIDs(3, 4)
	if err != nil {
		t.Fatalf("failed to delete non-existing friendship: %v", err)
	}
	if countThird != 0 {
		t.Fatalf("expected 0 rows affected for non-existing friendship, but got: %d", countThird)
	}
}

func TestPostgresFriendshipRepository_AnswerFriendRequest(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	friendshipRepo := NewPostgresFriendshipRepository(&db)
	// Insert test friendship
	friendships := []any{
		&models.Friendship{RequesterID: 2, AddresseeID: 1, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 1, AddresseeID: 4, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 3, AddresseeID: 1, Status: models.FriendshipStatusAccepted},
	}

	if err := db.Insert(friendships...); err != nil {
		t.Fatalf("failed to insert test friendship: %v", err)
	}

	// Answer the friend request
	if err := friendshipRepo.AnswerFriendRequest(1, 2, models.FriendshipStatusAccepted); err != nil {
		t.Fatalf("failed to answer friend request: %v", err)
	}
	// Verify the status update
	updatedFriendship, err := friendshipRepo.FindBetweenUsers(2, 1)
	if err != nil {
		t.Fatalf("failed to find friendship after answering request: %v", err)
	}
	if updatedFriendship == nil {
		t.Fatal("expected to find friendship after answering request, but got nil")
	}
	if updatedFriendship.Status != models.FriendshipStatusAccepted {
		t.Fatalf("expected friendship status to be 'Accepted', but got: %v", updatedFriendship.Status)
	}

	// Try to answer a non-pending request
	if err := friendshipRepo.AnswerFriendRequest(1, 3, models.FriendshipStatusIgnored); err == nil {
		t.Fatalf("expected error when answering non-pending request, but got: %v", err)
	}

	// Try to answer a request where user is not the addressee
	if err := friendshipRepo.AnswerFriendRequest(1, 4, models.FriendshipStatusAccepted); err == nil {
		t.Fatalf("expected error when user is not the addressee, but got: %v", err)
	}

}
