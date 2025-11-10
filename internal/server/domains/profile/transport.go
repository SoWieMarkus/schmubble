package profile

import (
	"time"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
)

type ProfileDTO struct {
	UserID      int64     `json:"userID"`
	DisplayName string    `json:"displayName"`
	Avatar      string    `json:"avatar"`
	Elo         int       `json:"elo"`
	Online      bool      `json:"online"`
	CreatedAt   time.Time `json:"createdAt"`
}

func NewProfileDTO(profile models.Profile) *ProfileDTO {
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
	SchmubbleStatistics *models.SchmubbleStatistics `json:"schmubbleStatistics"`
	LevelStatistics     *models.LevelStatistics     `json:"levelStatistics"`
}

func NewProfileWithStatisticsDTO(profile models.Profile, schmubbleStatistics *models.SchmubbleStatistics, levelStatistics *models.LevelStatistics) *ProfileWithStatisticsDTO {
	return &ProfileWithStatisticsDTO{
		ProfileDTO:          *NewProfileDTO(profile),
		SchmubbleStatistics: schmubbleStatistics,
		LevelStatistics:     levelStatistics,
	}
}
