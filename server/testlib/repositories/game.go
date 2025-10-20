package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockGameRepository struct {
	MockCreateGameFunc              func(game *models.Game, participants []models.GameParticipant) error
	MockActiveGamesCountByCreatorId int64
	MockParticipantsOfGame          map[int64][]models.GameParticipant
	MockAbandonGame                 func(gameId int64) error
	MockStartGame                   func(gameId int64) error
	MockEndGame                     func(gameId int64) error
}

func (m *MockGameRepository) CreateGame(game *models.Game, participants []models.GameParticipant) error {
	return m.MockCreateGameFunc(game, participants)
}

func (m *MockGameRepository) GetActiveGamesCountByCreatorId(creatorId int64) int64 {
	return m.MockActiveGamesCountByCreatorId
}

func (m *MockGameRepository) GetParticipantsOfGame(gameId int64) []models.GameParticipant {
	return m.MockParticipantsOfGame[gameId]
}

func (m *MockGameRepository) AbandonGame(gameId int64) error {
	return m.MockAbandonGame(gameId)
}
func (m *MockGameRepository) StartGame(gameId int64) error {
	return m.MockStartGame(gameId)
}
func (m *MockGameRepository) EndGame(gameId int64) error {
	return m.MockEndGame(gameId)
}
