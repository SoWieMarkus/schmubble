package models

type UserProfileWithStatistics struct {
	UserProfile         `json:"profile"`
	SchmubbleStatistics *SchmubbleStatistics `json:"schmubbleStatistics"`
}
