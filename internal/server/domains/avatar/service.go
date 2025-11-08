package avatar

import "github.com/SoWieMarkus/schmubble/internal/server/domains/avatar/repository"

type Service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetAvatar(name string) ([]byte, error) {
	return s.repo.GetAvatar(name)
}

func (s *Service) GetAvailableAvatars() []string {
	return s.repo.GetAvailableAvatars()
}
