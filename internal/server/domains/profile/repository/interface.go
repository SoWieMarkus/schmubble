package repository

import profileModels "github.com/SoWieMarkus/schmubble/internal/server/domains/profile/models"

type Repository interface {
	GetProfile(userID int64) (*profileModels.Profile, error)
	GetProfilesByName(displayName string) ([]profileModels.Profile, error)
}
