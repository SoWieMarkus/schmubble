package user

import (
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

// SummaryResponse is the compact view of a user that other features embed
// (friend lists, game players).
type SummaryResponse struct {
	ID          int64  `json:"id"          example:"2"`
	Username    string `json:"username"    example:"anna"`
	DisplayName string `json:"displayName" example:"Anna"`
	Avatar      string `json:"avatar"      example:"chester"`
	// Design on the back of the user's tiles, see GET /account/skins.
	Skin string `json:"skin" example:"default"`
}

type ProfileResponse struct {
	SummaryResponse
	CreatedAt time.Time `json:"createdAt"`
	// How the logged in user relates to this user.
	Relation Relation `json:"relation" enums:"self,none,friends,incoming,outgoing"`
	// Level of the user, computed from the XP, see GET /progress.
	Level int           `json:"level" example:"7"`
	Stats StatsResponse `json:"stats"`
}

type StatsResponse struct {
	GamesFinished int `json:"gamesFinished" example:"12"`
	GamesWon      int `json:"gamesWon"      example:"7"`
	BestGameScore int `json:"bestGameScore" example:"412"`
	BestMoveScore int `json:"bestMoveScore" example:"86"`
	// Main word of the best move, empty before the first move.
	BestMoveWord string `json:"bestMoveWord" example:"QUIZ"`
	// Daily challenge streak, see GET /daily.
	Streak StreakStatsResponse `json:"streak"`
}

type StreakStatsResponse struct {
	// Days in a row with a daily challenge played, one missed day per week
	// is forgiven.
	Current int `json:"current" example:"12"`
	Longest int `json:"longest" example:"30"`
}

type UpdateProfileBody struct {
	DisplayName string `json:"displayName" validate:"required,max=32"          example:"Markus"`
	Avatar      string `json:"avatar"      validate:"required,max=64"          example:"chester"`
	Locale      string `json:"locale"      validate:"required,oneof=en de"     example:"de"`
}

// ToSummary builds the compact response of a user.
func ToSummary(u User) SummaryResponse {
	return SummaryResponse{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, Avatar: u.Avatar, Skin: u.Skin}
}

func toProfileResponse(p Profile) ProfileResponse {
	return ProfileResponse{
		SummaryResponse: ToSummary(p.User),
		CreatedAt:       p.CreatedAt,
		Relation:        p.Relation,
		Level:           progress.Level(p.XP).Level,
		Stats: StatsResponse{
			GamesFinished: p.Stats.GamesFinished,
			GamesWon:      p.Stats.GamesWon,
			BestGameScore: p.Stats.BestGameScore,
			BestMoveScore: p.Stats.BestMoveScore,
			BestMoveWord:  p.Stats.BestMoveWord,
			Streak:        StreakStatsResponse{Current: p.Stats.StreakCurrent, Longest: p.Stats.StreakLongest},
		},
	}
}
