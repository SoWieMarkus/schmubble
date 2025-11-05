package bot

import (
	botRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/bot/repository"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/errors"
)

type Service struct {
	bots botRepository.Repository
}

func NewService(bots botRepository.Repository) *Service {
	return &Service{
		bots: bots,
	}
}

var ErrBotNotFound = errors.NewError(404, "service.bot.not_found", "bot not found")

func (s *Service) GetBotByID(id int64) (*BotDTO, error) {
	bot, err := s.bots.GetBotByID(id)
	if err != nil {
		return nil, &ErrBotNotFound
	}

	return &BotDTO{
		ID:           bot.ID,
		Name:         bot.Name,
		AverageScore: bot.AverageScore,
		Avatar:       bot.Avatar,
	}, nil
}
