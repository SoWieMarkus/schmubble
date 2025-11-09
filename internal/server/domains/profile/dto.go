package profile

import (
	"time"

	profilemodels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"
	schmubblemodels "github.com/SoWieMarkus/schmubble/internal/server/domains/schmubble/models"
)

type ProfileDTO struct {
	UserID      int64     `json:"userID"`
	DisplayName string    `json:"displayName"`
	Avatar      string    `json:"avatar"`
	Elo         int       `json:"elo"`
	Online      bool      `json:"online"`
	CreatedAt   time.Time `json:"createdAt"`
}

func NewProfileDTO(profile profilemodels.Profile) *ProfileDTO {
	return &ProfileDTO{
		UserID:      profile.UserID,
		DisplayName: profile.DisplayName,
		Avatar:      profile.Avatar,
		Elo:         profile.Elo,
		Online:      profile.Online,
		CreatedAt:   profile.CreatedAt,
	}
}

type ProfileWithStatisticsDTO struct {
	ProfileDTO
	Statistics *schmubblemodels.Statistics `json:"statistics"`
}

func NewProfileWithStatisticsDTO(profile profilemodels.Profile, statistics *schmubblemodels.Statistics) *ProfileWithStatisticsDTO {
	return &ProfileWithStatisticsDTO{
		ProfileDTO: *NewProfileDTO(profile),
		Statistics: statistics,
	}
}
