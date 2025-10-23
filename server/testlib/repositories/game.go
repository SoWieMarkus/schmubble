package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockGameRepository struct {
	MockCreateGameFunc              func(game *models.Game, participants []*models.GameParticipant) error
	MockActiveGamesCountByCreatorId int64
	MockParticipantsOfGame          map[int64][]models.GameParticipant
	MockAbandonGame                 func(gameID int64) error
	MockStartGame                   func(gameID int64) error
	MockEndGame                     func(gameID int64) error
	MockGameById                    map[int64]*models.Game
	MockAnswerGameInvitation        func(gameID int64, userID int64, accept bool) error
	MockGameExists                  map[int64]bool
	MockGameInvitations             map[int64][]models.GameWithCreator
	MockRunningGamesOfUser          map[int64][]models.GameWithParticipantProfiles
}

func (m *MockGameRepository) CreateGame(game *models.Game, participants []*models.GameParticipant) error {
	return m.MockCreateGameFunc(game, participants)
}

func (m *MockGameRepository) GetActiveGamesCountByCreatorId(creatorId int64) int64 {
	return m.MockActiveGamesCountByCreatorId
}

func (m *MockGameRepository) GetParticipantsOfGame(gameID int64) []models.GameParticipant {
	return m.MockParticipantsOfGame[gameID]
}

func (m *MockGameRepository) AbandonGame(gameID int64) error {
	return m.MockAbandonGame(gameID)
}
func (m *MockGameRepository) StartGame(gameID int64) error {
	return m.MockStartGame(gameID)
}
func (m *MockGameRepository) EndGame(gameID int64) error {
	return m.MockEndGame(gameID)
}

func (m *MockGameRepository) GetGameById(gameID int64) *models.Game {
	return m.MockGameById[gameID]
}

func (m *MockGameRepository) AnswerGameInvitation(gameID int64, userID int64, accept bool) error {
	return m.MockAnswerGameInvitation(gameID, userID, accept)
}

func (m *MockGameRepository) GameExists(gameID int64) bool {
	exists, ok := m.MockGameExists[gameID]
	return ok && exists
}

func (m *MockGameRepository) GetGameInvitations(userID int64) []models.GameWithCreator {
	return m.MockGameInvitations[userID]
}

func (m *MockGameRepository) GetRunningGamesOfUser(userID int64) []models.GameWithParticipantProfiles {
	games := m.MockRunningGamesOfUser[userID]
	if games == nil {
		return []models.GameWithParticipantProfiles{}
	}
	return games
}
