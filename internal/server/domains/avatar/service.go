package avatar

import "github.com/SoWieMarkus/schmubble/internal/server/repository"

type Service struct {
	avatars repository.Avatar
}

func NewService(avatars repository.Avatar) *Service {
	return &Service{
		avatars: avatars,
	}
}

func (s *Service) GetAvatar(name string) ([]byte, error) {
	return s.avatars.GetAvatar(name)
}

func (s *Service) GetAvailableAvatars() []string {
	return s.avatars.GetAvailableAvatars()
}
