package language

import (
	"github.com/SoWieMarkus/schmubble/internal/server/repository"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Service struct {
	languages repository.Language
}

func NewService(
	languages repository.Language,
) *Service {
	return &Service{
		languages: languages,
	}
}

func (s *Service) GetFlag(code language.Code) ([]byte, error) {
	lang, err := s.languages.GetFlag(code)
	if err != nil {
		return nil, err
	}
	return lang, nil
}
