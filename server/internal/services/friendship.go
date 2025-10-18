package services

import (
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
)

type FriendshipService struct {
	playerRepository     repositories.PlayerRepository
	friendshipRepository repositories.FriendshipRepository
}

func NewFriendshipService(playerRepo repositories.PlayerRepository, friendshipRepo repositories.FriendshipRepository) *FriendshipService {
	return &FriendshipService{
		playerRepository:     playerRepo,
		friendshipRepository: friendshipRepo,
	}
}

// Check if a friend request can be sent from requesterID to addresseeID
func (s *FriendshipService) canSendFriendRequest(requesterID, addresseeID int64) error {
	if requesterID == addresseeID {
		return fmt.Errorf("cannot send friend request to oneself")
	}

	// Check if requester exists
	requester, err := s.playerRepository.FindByUserId(requesterID)
	if err != nil {
		return fmt.Errorf("failed to find requester: %v", err)
	}
	if requester == nil {
		return fmt.Errorf("requester with ID %d does not exist", requesterID)
	}

	// Check if addressee exists
	addressee, err := s.playerRepository.FindByUserId(addresseeID)
	if err != nil {
		return fmt.Errorf("failed to find addressee: %v", err)
	}
	if addressee == nil {
		return fmt.Errorf("addressee with ID %d does not exist", addresseeID)
	}

	// Check existing friendship status
	friendship, err := s.friendshipRepository.FindBetweenUsers(requesterID, addresseeID)
	if err != nil {
		return err
	}

	// No existing friendship found, can send request
	if friendship == nil {
		return nil
	}

	switch friendship.Status {
	case models.FriendshipStatusPending:
		return fmt.Errorf("a friend request is already pending between these users")
	case models.FriendshipStatusAccepted:
		return fmt.Errorf("these users are already friends")
	case models.FriendshipStatusIgnored:
		if friendship.RequesterID == requesterID {
			return fmt.Errorf("the addressee has ignored the requester")
		}
		// If the requester had ignored the addressee, they can choose to unblock and send a request
		return nil
	default:
		return fmt.Errorf("unknown friendship status")
	}
}

// Send a friend request from requesterID to addresseeID
func (s *FriendshipService) AddFriend(requesterID, addresseeID int64) error {
	if err := s.canSendFriendRequest(requesterID, addresseeID); err != nil {
		return err
	}

	if _, err := s.friendshipRepository.DeleteByUserIDs(requesterID, addresseeID); err != nil {
		return err
	}

	friendship := &models.Friendship{
		RequesterID: requesterID,
		AddresseeID: addresseeID,
		Status:      models.FriendshipStatusPending,
		CreatedAt:   time.Now(),
	}

	return s.friendshipRepository.Create(friendship)
}

func (s *FriendshipService) DeclineRequest(userID, requesterID int64) error {
	friendship, err := s.friendshipRepository.FindBetweenUsers(requesterID, userID)
	if err != nil {
		return err
	}
	if friendship == nil || friendship.Status != models.FriendshipStatusPending {
		return fmt.Errorf("no pending friend request found from user %d to user %d", requesterID, userID)
	}

	if friendship.AddresseeID != userID {
		return fmt.Errorf("user %d is not the addressee of the friend request", userID)
	}

	count, err := s.friendshipRepository.Delete(friendship)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("failed to decline friend request, no rows deleted")
	}
	return nil
}

// Revoke a sent friend request from userID to addresseeID
func (s *FriendshipService) RevokeFriendRequest(userID, addresseeID int64) error {
	friendship, err := s.friendshipRepository.FindBetweenUsers(userID, addresseeID)
	if err != nil {
		return err
	}
	if friendship == nil || friendship.Status != models.FriendshipStatusPending {
		return fmt.Errorf("no pending friend request found between user %d and user %d", userID, addresseeID)
	}

	if friendship.RequesterID != userID {
		return fmt.Errorf("user %d is not the requester of the friend request", userID)
	}

	count, err := s.friendshipRepository.Delete(friendship)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("failed to revoke friend request, no rows deleted")
	}
	return nil
}

// Remove an existing friendship between userID and friendID
func (s *FriendshipService) RemoveFriend(userID, friendID int64) error {
	friendship, err := s.friendshipRepository.FindBetweenUsers(userID, friendID)
	if err != nil {
		return err
	}
	if friendship == nil || friendship.Status != models.FriendshipStatusAccepted {
		return fmt.Errorf("no accepted friendship found between user %d and user %d", userID, friendID)
	}
	count, err := s.friendshipRepository.DeleteByUserIDs(userID, friendID)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("failed to remove friend, no rows deleted")
	}
	return nil
}

// Answer a friend request (accept or ignore)
func (s *FriendshipService) AnswerFriendRequest(userID, requesterID int64, answer models.FriendshipStatus) error {
	if answer != models.FriendshipStatusAccepted && answer != models.FriendshipStatusIgnored {
		return fmt.Errorf("invalid answer status: %v", answer)
	}
	return s.friendshipRepository.AnswerFriendRequest(requesterID, userID, answer)
}
