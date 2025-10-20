package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockGameRepository struct {
	MockCreateGameFunc              func(game *models.Game, participants []models.GameParticipant) error
	MockActiveGamesCountByCreatorId int64
}

func (m *MockGameRepository) CreateGame(game *models.Game, participants []models.GameParticipant) error {
	return m.MockCreateGameFunc(game, participants)
}

func (m *MockGameRepository) GetActiveGamesCountByCreatorId(creatorId int64) int64 {
	return m.MockActiveGamesCountByCreatorId
}
