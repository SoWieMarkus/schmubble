package repositories

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
)

type FriendshipRepository interface {
	Repository[models.Friendship]
	GetFriendsOfUser(userID int64) ([]models.Friendship, error)
	GetIncomingFriendRequests(userID int64) ([]models.Friendship, error)
	GetOutgoingFriendRequests(userID int64) ([]models.Friendship, error)
	FindBetweenUsers(userID1, userID2 int64) (*models.Friendship, error)
	AnswerFriendRequest(requesterID, addresseeID int64, status models.FriendshipStatus) error
	DeleteByUserIDs(userID1, userID2 int64) (count int64, err error)
}

type PostgresFriendshipRepository struct {
	*PostgresRepository[models.Friendship]
}

func NewPostgresFriendshipRepository(db *db.Database) *PostgresFriendshipRepository {
	return &PostgresFriendshipRepository{
		PostgresRepository: NewPostgresRepository[models.Friendship](db),
	}
}

// Get all accepted friendships for a user
func (r *PostgresFriendshipRepository) GetFriendsOfUser(userID int64) ([]models.Friendship, error) {
	var friendships []models.Friendship
	tableName := models.Friendship{}.TableName()
	_, err := r.DB.Select(&friendships, "SELECT * FROM "+tableName+" WHERE (requester_id = $1 OR addressee_id = $1) AND status = $2", userID, models.FriendshipStatusAccepted)
	if err != nil {
		return nil, err
	}
	return friendships, nil
}

// Get incoming friend requests for a user
func (r *PostgresFriendshipRepository) GetIncomingFriendRequests(userID int64) ([]models.Friendship, error) {
	var friendships []models.Friendship
	tableName := models.Friendship{}.TableName()
	_, err := r.DB.Select(&friendships, "SELECT * FROM "+tableName+" WHERE addressee_id = $1 AND status = $2", userID, models.FriendshipStatusPending)
	if err != nil {
		return nil, err
	}
	return friendships, nil
}

// Get all outgoing friend requests sent by the user
func (r *PostgresFriendshipRepository) GetOutgoingFriendRequests(userID int64) ([]models.Friendship, error) {
	var friendships []models.Friendship
	tableName := models.Friendship{}.TableName()
	_, err := r.DB.Select(&friendships, "SELECT * FROM "+tableName+" WHERE requester_id = $1 AND status = $2", userID, models.FriendshipStatusPending)
	if err != nil {
		return nil, err
	}
	return friendships, nil
}

// Find the friendship between two users, regardless of who is the requester or addressee
func (r *PostgresFriendshipRepository) FindBetweenUsers(userID1, userID2 int64) (*models.Friendship, error) {
	var friendships []models.Friendship
	tableName := models.Friendship{}.TableName()
	// Can not use SelectOne here because the friendship might not exist
	_, err := r.DB.Select(&friendships, "SELECT * FROM "+tableName+" WHERE (requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)", userID1, userID2)
	if err != nil {
		return nil, err
	}
	if len(friendships) == 0 {
		return nil, nil
	}
	return &friendships[0], nil
}

// Delete the friendship between two users
func (r *PostgresFriendshipRepository) DeleteByUserIDs(userID1, userID2 int64) (int64, error) {
	tableName := models.Friendship{}.TableName()
	result, err := r.DB.Exec("DELETE FROM "+tableName+" WHERE (requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)", userID1, userID2)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresFriendshipRepository) FindById(id int64) (*models.Friendship, error) {
	var friendship models.Friendship
	tableName := models.Friendship{}.TableName()
	if err := r.DB.SelectOne(&friendship, "SELECT * FROM "+tableName+" WHERE id = $1", id); err != nil {
		return nil, err
	}
	return &friendship, nil
}

func (r *PostgresFriendshipRepository) AnswerFriendRequest(userID, requesterID int64, answer models.FriendshipStatus) error {
	tableName := models.Friendship{}.TableName()
	result, err := r.DB.Exec("UPDATE "+tableName+" SET status = $1 WHERE requester_id = $2 AND addressee_id = $3 AND status = $4", answer, requesterID, userID, models.FriendshipStatusPending)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("no pending friend request found from user %d to user %d", requesterID, userID)
	}
	return nil
}
