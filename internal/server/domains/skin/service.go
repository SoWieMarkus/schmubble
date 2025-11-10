package skin

import (
	"github.com/SoWieMarkus/schmubble/internal/server/repository"
)

type Service struct {
	skins repository.Skin
}

func NewService(skins repository.Skin) *Service {
	return &Service{
		skins: skins,
	}
}

func (s *Service) GetSkin(name string) ([]byte, error) {
	return s.skins.GetSkin(name)
}

func (s *Service) GetAvailableSkins() []string {
	return s.skins.GetAvailableSkins()
}
