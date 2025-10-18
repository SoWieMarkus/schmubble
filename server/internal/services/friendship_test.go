package services

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func createFriendshipService(db db.Database) *FriendshipService {
	playerRepository := repositories.NewPostgresPlayerRepository(&db)
	friendshipRepository := repositories.NewPostgresFriendshipRepository(&db)
	return NewFriendshipService(playerRepository, friendshipRepository)
}

func TestFriendshipService_canSendFriendRequest(t *testing.T) {
	tests := []struct {
		name         string
		existingData []any
		requesterID  int64
		addresseeID  int64
		expectError  bool
	}{
		{
			name:        "cannot send request to oneself",
			requesterID: 1,
			addresseeID: 1,
			expectError: true,
		},
		{
			name: "cannot send request when requester does not exist",
			existingData: []any{
				&models.Player{UserID: 2},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "cannot send request when addressee does not exist",
			existingData: []any{
				&models.Player{UserID: 1},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "cannot send request friendship in state accepted",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
				&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusAccepted},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "cannot send request friendship in state accepted (reversed IDs)",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
				&models.Friendship{RequesterID: 2, AddresseeID: 1, Status: models.FriendshipStatusAccepted},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "cannot send request friendship in state pending",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
				&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusPending},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "cannot send request friendship in state pending (reversed IDs)",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
				&models.Friendship{RequesterID: 2, AddresseeID: 1, Status: models.FriendshipStatusPending},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "cannot send request if requester has been ignored by addressee",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
				&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusIgnored},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: true,
		},
		{
			name: "addressee can send request if they have ignored the requester",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
				&models.Friendship{RequesterID: 2, AddresseeID: 1, Status: models.FriendshipStatusIgnored},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: false,
		},
		{
			name: "can send request to another player with no existing friendship",
			existingData: []any{
				&models.Player{UserID: 1},
				&models.Player{UserID: 2},
			},
			requesterID: 1,
			addresseeID: 2,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			if err := db.CreateTable(
				db.AddTable(models.Player{}),
				db.AddTable(models.Friendship{}),
			); err != nil {
				t.Fatalf("failed to create tables: %v", err)
			}
			if err := db.Insert(tt.existingData...); err != nil {
				t.Fatalf("failed to insert existing data: %v", err)
			}

			friendshipService := createFriendshipService(db)
			err := friendshipService.canSendFriendRequest(tt.requesterID, tt.addresseeID)
			if (err != nil) != tt.expectError {
				t.Errorf("unexpected error status: got %v, want %v", err, tt.expectError)
			}
		})
	}
}

func TestFriendshipService_SendFriendRequest(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	if err := db.CreateTable(
		db.AddTable(models.Player{}),
		db.AddTable(models.Friendship{}),
	); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}
	if err := db.Insert(
		&models.Player{UserID: 1},
		&models.Player{UserID: 2},
		&models.Player{UserID: 3},
		&models.Player{UserID: 4},
		&models.Friendship{RequesterID: 3, AddresseeID: 4, Status: models.FriendshipStatusIgnored},
	); err != nil {
		t.Fatalf("failed to insert players: %v", err)
	}

	friendshipService := createFriendshipService(db)
	err := friendshipService.AddFriend(1, 2)
	if err != nil {
		t.Fatalf("failed to send friend request: %v", err)
	}

	friendShip, err := friendshipService.friendshipRepository.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship: %v", err)
	}
	if friendShip == nil {
		t.Fatalf("expected friendship to be created, but it was not found")
	}
	if friendShip.RequesterID != 1 || friendShip.AddresseeID != 2 || friendShip.Status != models.FriendshipStatusPending || friendShip.CreatedAt.IsZero() {
		t.Errorf("unexpected friendship data: %+v", friendShip)
	}

	err = friendshipService.AddFriend(1, 2)
	if err == nil {
		t.Fatalf("expected error when sending duplicate friend request, but got none")
	}

	err = friendshipService.AddFriend(2, 1)
	if err == nil {
		t.Fatalf("expected error when sending duplicate friend request in reverse order, but got none")
	}

	err = friendshipService.AddFriend(1, 1)
	if err == nil {
		t.Fatalf("expected error when sending friend request to self, but got none")
	}

	err = friendshipService.AddFriend(1, 999)
	if err == nil {
		t.Fatalf("expected error when sending friend request to non-existing user, but got none")
	}

	err = friendshipService.AddFriend(3, 4)
	if err == nil {
		t.Fatalf("expected error when sending friend request to ignored user, but got none")
	}

	err = friendshipService.AddFriend(4, 3)
	if err != nil {
		t.Fatalf("failed to send friend request from unblocker: %v", err)
	}
}

func TestFriendshipService_DeclineRequest(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	if err := db.CreateTable(
		db.AddTable(models.Player{}),
		db.AddTable(models.Friendship{}),
	); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}
	if err := db.Insert(
		&models.Player{UserID: 1},
		&models.Player{UserID: 2},
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusPending},
	); err != nil {
		t.Fatalf("failed to insert players and friendship: %v", err)
	}

	friendshipService := createFriendshipService(db)

	// Attempt to decline the friend request by the requester (should fail)
	err := friendshipService.DeclineRequest(1, 2)
	if err == nil {
		t.Fatalf("expected error when requester tries to decline their own request, but got none")
	}

	// Decline the friend request correctly
	err = friendshipService.DeclineRequest(2, 1)
	if err != nil {
		t.Fatalf("failed to decline friend request: %v", err)
	}

	// Validate that the friendship has been deleted
	friendship, err := friendshipService.friendshipRepository.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship: %v", err)
	}
	if friendship != nil {
		t.Fatalf("expected friendship to be deleted after declining, but it still exists: %+v", friendship)
	}

	// Attempt to decline a non-existing friend request
	err = friendshipService.DeclineRequest(2, 1)
	if err == nil {
		t.Fatalf("expected error when declining non-existing friend request, but got none")
	}
}

func TestFriendshipService_RevokeFriendRequest(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	if err := db.CreateTable(
		db.AddTable(models.Player{}),
		db.AddTable(models.Friendship{}),
	); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}
	if err := db.Insert(
		&models.Player{UserID: 1},
		&models.Player{UserID: 2},
		&models.Player{UserID: 3},
		&models.Player{UserID: 4},
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 1, AddresseeID: 3, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 1, AddresseeID: 4, Status: models.FriendshipStatusIgnored},
	); err != nil {
		t.Fatalf("failed to insert players and friendship: %v", err)
	}

	friendshipService := createFriendshipService(db)

	// Attempt to revoke the friend request by the addressee (should fail)
	err := friendshipService.RevokeFriendRequest(2, 1)
	if err == nil {
		t.Fatalf("expected error when addressee tries to revoke the request, but got none")
	}

	// Revoke the friend request correctly
	err = friendshipService.RevokeFriendRequest(1, 2)
	if err != nil {
		t.Fatalf("failed to revoke friend request: %v", err)
	}

	// Validate that the friendship has been deleted
	friendship, err := friendshipService.friendshipRepository.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship: %v", err)
	}
	if friendship != nil {
		t.Fatalf("expected friendship to be deleted after revoking, but it still exists: %+v", friendship)
	}

	// Attempt to revoke a non-existing friend request
	err = friendshipService.RevokeFriendRequest(1, 2)
	if err == nil {
		t.Fatalf("expected error when revoking non-existing friend request, but got none")
	}

	// Attempt to revoke an accepted friendship
	err = friendshipService.RevokeFriendRequest(1, 3)
	if err == nil {
		t.Fatalf("expected error when revoking accepted friendship, but got none")
	}

	// Attempt to revoke an ignored friendship
	err = friendshipService.RevokeFriendRequest(1, 4)
	if err == nil {
		t.Fatalf("expected error when revoking ignored friendship, but got none")
	}
}

func TestFriendshipService_RemoveFriend(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	if err := db.CreateTable(
		db.AddTable(models.Player{}),
		db.AddTable(models.Friendship{}),
	); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}
	if err := db.Insert(
		&models.Player{UserID: 1},
		&models.Player{UserID: 2},
		&models.Player{UserID: 3},
		&models.Player{UserID: 4},
		&models.Friendship{RequesterID: 1, AddresseeID: 2, Status: models.FriendshipStatusAccepted},
		&models.Friendship{RequesterID: 1, AddresseeID: 3, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 1, AddresseeID: 4, Status: models.FriendshipStatusIgnored},
	); err != nil {
		t.Fatalf("failed to insert players and friendship: %v", err)
	}

	friendshipService := createFriendshipService(db)
	// Remove an existing friend
	err := friendshipService.RemoveFriend(1, 2)
	if err != nil {
		t.Fatalf("failed to remove friend: %v", err)
	}

	// Validate that the friendship has been deleted
	friendship, err := friendshipService.friendshipRepository.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship: %v", err)
	}
	if friendship != nil {
		t.Fatalf("expected friendship to be deleted after removal, but it still exists: %+v", friendship)
	}

	// Attempt to remove a non-existing friend
	err = friendshipService.RemoveFriend(1, 2)
	if err == nil {
		t.Fatalf("expected error when removing non-existing friend, but got none")
	}

	// Attempt to remove a pending friendship
	err = friendshipService.RemoveFriend(1, 3)
	if err == nil {
		t.Fatalf("expected error when removing pending friendship, but got none")
	}

	// Attempt to remove an ignored friendship
	err = friendshipService.RemoveFriend(1, 4)
	if err == nil {
		t.Fatalf("expected error when removing ignored friendship, but got none")
	}
}

func TestFriendshipService_AnswerFriendRequest(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	if err := db.CreateTable(
		db.AddTable(models.Player{}),
		db.AddTable(models.Friendship{}),
	); err != nil {
		t.Fatalf("failed to create tables: %v", err)
	}
	if err := db.Insert(
		&models.Player{UserID: 1},
		&models.Player{UserID: 2},
		&models.Player{UserID: 3},
		&models.Player{UserID: 4},
		&models.Friendship{RequesterID: 2, AddresseeID: 1, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 3, AddresseeID: 1, Status: models.FriendshipStatusPending},
		&models.Friendship{RequesterID: 1, AddresseeID: 4, Status: models.FriendshipStatusPending},
	); err != nil {
		t.Fatalf("failed to insert players and friendship: %v", err)
	}

	friendshipService := createFriendshipService(db)

	// Accept the friend request
	err := friendshipService.AnswerFriendRequest(1, 2, models.FriendshipStatusAccepted)
	if err != nil {
		t.Fatalf("failed to accept friend request: %v", err)
	}

	// Validate that the friendship status has been updated
	friendship, err := friendshipService.friendshipRepository.FindBetweenUsers(1, 2)
	if err != nil {
		t.Fatalf("failed to find friendship: %v", err)
	}
	if friendship == nil || friendship.Status != models.FriendshipStatusAccepted {
		t.Fatalf("expected friendship status to be accepted, but got: %+v", friendship)
	}

	// Block the friend request
	err = friendshipService.AnswerFriendRequest(1, 3, models.FriendshipStatusIgnored)
	if err != nil {
		t.Fatalf("failed to ignore friend request: %v", err)
	}
	// Validate that the friendship status has been updated
	friendship, err = friendshipService.friendshipRepository.FindBetweenUsers(1, 3)
	if err != nil {
		t.Fatalf("failed to find friendship: %v", err)
	}
	if friendship == nil || friendship.Status != models.FriendshipStatusIgnored {
		t.Fatalf("expected friendship status to be ignored, but got: %+v", friendship)
	}

	// Attempt to answer a non-existing friend request
	err = friendshipService.AnswerFriendRequest(1, 999, models.FriendshipStatusAccepted)
	if err == nil {
		t.Fatalf("expected error when answering non-existing friend request, but got none")
	}

	// Attempt to answer a friend request by the requester (should fail)
	err = friendshipService.AnswerFriendRequest(1, 4, models.FriendshipStatusAccepted)
	if err == nil {
		t.Fatalf("expected error when requester tries to answer their own request, but got none")
	}

	// Attempt to answer with an invalid status
	err = friendshipService.AnswerFriendRequest(1, 4, "invalid_status")
	if err == nil {
		t.Fatalf("expected error when answering with invalid status, but got none")
	}
}
