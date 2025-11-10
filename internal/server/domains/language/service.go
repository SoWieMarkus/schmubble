package language

import "github.com/SoWieMarkus/schmubble/internal/server/repository"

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
