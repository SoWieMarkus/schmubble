package bot

import (
	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/server/repository"
	"github.com/SoWieMarkus/schmubble/internal/shared/errors"
)

type Service struct {
	bots repository.Bot
}

func NewService(bots repository.Bot) *Service {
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
