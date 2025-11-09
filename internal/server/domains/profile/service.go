package profile

import (
	"net/http"

	profilemodels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	profilerepository "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/repository"
	"github.com/SoWieMarkus/schmubble/internal/shared/errors"
)

type Service struct {
	profiles profilerepository.Repository
}

func NewService(profiles profilerepository.Repository) *Service {
	return &Service{
		profiles: profiles,
	}
}

var ErrProfileNotFound = errors.NewError(http.StatusNotFound, "service.profile.not_found", "Profile not found")

func (s *Service) GetProfile(userID int64) (*profilemodels.Profile, error) {
	profile, err := s.profiles.GetProfile(userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, &ErrProfileNotFound
	}
	return profile, nil
}

func (s *Service) GetProfilesByName(displayName string) ([]profilemodels.Profile, error) {
	profiles, err := s.profiles.GetProfilesByName(displayName)
	if err != nil {
		return nil, err
	}
	return profiles, nil
}
