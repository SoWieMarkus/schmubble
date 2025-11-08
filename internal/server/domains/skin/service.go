package skin

import skinRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/skin/repository"

type Service struct {
	repo skinRepository.Repository
}

func NewService(repo skinRepository.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetSkin(name string) ([]byte, error) {
	return s.repo.GetSkin(name)
}

func (s *Service) GetAvailableSkins() []string {
	return s.repo.GetAvailableSkins()
}
