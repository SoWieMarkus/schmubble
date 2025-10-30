package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockGameRepository struct {
	MockCreateGameFunc              func(game *models.SchmubbleGame, participants []*models.SchmubblePlayer) error
	MockActiveGamesCountByCreatorId int64
	MockGamePlayersByGameID         map[int64][]*models.SchmubblePlayer
	MockGameById                    map[int64]*models.SchmubbleGame
	MockAnswerGameInvitation        func(gameID int64, userID int64, accept bool) error
	MockGameMovesByGameID           map[int64][]*models.SchmubbleMove
}

func (m *MockGameRepository) Create(game *models.SchmubbleGame, participants []*models.SchmubblePlayer) error {
	return m.MockCreateGameFunc(game, participants)
}

func (m *MockGameRepository) GetActiveGamesCountByCreatorId(creatorId int64) int64 {
	return m.MockActiveGamesCountByCreatorId
}

func (m *MockGameRepository) GetGamePlayersByGameID(gameID int64) ([]*models.SchmubblePlayer, error) {
	return m.MockGamePlayersByGameID[gameID], nil
}

func (m *MockGameRepository) GetGameById(gameID int64) (*models.SchmubbleGame, error) {
	return m.MockGameById[gameID], nil
}

func (m *MockGameRepository) AnswerGameInvitation(gameID int64, userID int64, accept bool) error {
	return m.MockAnswerGameInvitation(gameID, userID, accept)
}

func (m *MockGameRepository) GetGameMovesByGameID(gameID int64) ([]*models.SchmubbleMove, error) {
	games, ok := m.MockGameMovesByGameID[gameID]
	if !ok {
		return []*models.SchmubbleMove{}, nil
	}
	return games, nil
}
