package repositories

import (
	"github.com/SoWieMarkus/schmubble/server/internal/models"
)

type MockBotRepository struct {
	MockBotWithIdExists map[int64]bool
	MockBotById         *models.Bot
}

func (m *MockBotRepository) GetBotById(id int64) *models.Bot {
	return m.MockBotById
}

func (m *MockBotRepository) BotWithIdExists(botID int64) bool {
	exists, ok := m.MockBotWithIdExists[botID]
	return exists && ok
}
