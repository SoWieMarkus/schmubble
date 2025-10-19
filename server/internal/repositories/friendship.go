package repositories

import (
	"database/sql"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type FriendRepository interface {
	// Delete all friendships by the given user ID.
	// This will not remove the friendship for the other user.
	// But it will delete all friendship requests involving the user.
	DeleteFriendshipsByUserId(userId int64) error
	// Get all incoming friendship requests for the given user ID
	GetIncomingFriendRequests(userId int64) ([]*models.FriendshipRequest, error)
	// Get all outgoing friendship requests for the given user ID
	GetOutgoingFriendRequests(userId int64) ([]*models.FriendshipRequest, error)
}

type PostgresFriendRepository struct {
	db *db.Database
}

func NewPostgresFriendRepository(db *db.Database) *PostgresFriendRepository {
	if err := db.CreateTable(
		db.AddTable(models.Friendship{}),
		db.AddTable(models.FriendshipRequest{}),
	); err != nil {
		panic(err)
	}
	return &PostgresFriendRepository{db: db}
}

func (r *PostgresFriendRepository) DeleteFriendshipsByUserId(userId int64) error {
	transaction, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err := transaction.Rollback(); err != nil && err != sql.ErrTxDone {
			slog.Error("failed to rollback transaction", "error", err)
		}
	}()

	// Delete all friendships where the user is either the user or the friend
	friendshipTableName := models.Friendship{}.TableName()
	if _, err := transaction.Exec("DELETE FROM "+friendshipTableName+" WHERE user_id = $1", userId); err != nil {
		return err
	}

	// Delete all friendship requests where the user is either the requester or the addressee
	friendshipRequestTableName := models.FriendshipRequest{}.TableName()
	if _, err := transaction.Exec("DELETE FROM "+friendshipRequestTableName+" WHERE requester_id = $1 OR addressee_id = $1", userId); err != nil {
		return err
	}
	return transaction.Commit()
}

func (r *PostgresFriendRepository) GetIncomingFriendRequests(userId int64) ([]*models.FriendshipRequest, error) {
	var requests []*models.FriendshipRequest
	tableName := models.FriendshipRequest{}.TableName()
	if _, err := r.db.Select(&requests, "SELECT * FROM "+tableName+" WHERE addressee_id = $1", userId); err != nil {
		return nil, err
	}
	return requests, nil
}

func (r *PostgresFriendRepository) GetOutgoingFriendRequests(userId int64) ([]*models.FriendshipRequest, error) {
	var requests []*models.FriendshipRequest
	tableName := models.FriendshipRequest{}.TableName()
	if _, err := r.db.Select(&requests, "SELECT * FROM "+tableName+" WHERE requester_id = $1", userId); err != nil {
		return nil, err
	}
	return requests, nil
}
