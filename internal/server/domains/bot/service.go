package bot

import (
	"github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
	botRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/repository"
	"github.com/SoWieMarkus/schmubble/internal/shared/errors"
)

type Service struct {
	bots botRepository.Repository
}

func NewService(bots botRepository.Repository) *Service {
	return &Service{
		bots: bots,
	}
}

var ErrBotNotFound = errors.NewError(404, "service.bot.not_found", "Bot not found")

func (s *Service) GetBotByID(id int64) (*models.Bot, error) {
	bot, err := s.bots.GetBotByID(id)
	if err != nil {
		return nil, err
	}
	if bot == nil {
		return nil, &ErrBotNotFound
	}
	return bot, nil
}

func (s *Service) GetAllBots() ([]models.Bot, error) {
	bots, err := s.bots.GetAllBots()
	if err != nil {
		return nil, err
	}
	return bots, nil
}
