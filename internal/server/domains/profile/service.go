package profile

import (
	"log/slog"
	"net/http"

	profilerepository "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/repository"
	schmubblemodels "github.com/SoWieMarkus/schmubble/internal/server/domains/schmubble/models"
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

func (s *Service) GetProfile(userID int64) (*ProfileWithStatisticsDTO, error) {
	profile, err := s.profiles.GetProfile(userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, &ErrProfileNotFound
	}
	return NewProfileWithStatisticsDTO(*profile, schmubblemodels.Statistics{}), nil
}

func (s *Service) GetProfilesByName(displayName string) ([]ProfileDTO, error) {
	profiles, err := s.profiles.GetProfilesByName(displayName)
	slog.Info("profiles", "len", len(profiles), "displayName", displayName)
	if err != nil {
		return nil, err
	}
	dtos := make([]ProfileDTO, len(profiles))
	for i, profile := range profiles {
		dtos[i] = *NewProfileDTO(profile)
	}
	return dtos, nil
}
