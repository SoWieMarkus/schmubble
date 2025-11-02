package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type SchmubbleStatistics struct {
	// The ID of the user these statistics belong to
	UserID int64 `db:"user_id,primarykey" json:"userID"`
	// Total number of games played by the user
	GamesPlayed int `db:"games_played" json:"gamesPlayed"`
	// Total number of games won by the user
	GamesWon int `db:"games_won" json:"gamesWon"`
	// Total number of games lost by the user
	GamesLost int `db:"games_lost" json:"gamesLost"`
	// Total number of games that ended in a draw
	GamesDrawn int `db:"games_drawn" json:"gamesDrawn"`
	// Total number of games the user forfeited
	GamesForfeited int `db:"games_forfeited" json:"gamesForfeited"`
	// The best word played by the user and its score
	BestWord      *string    `db:"best_word" json:"bestWord"`
	BestWordScore *int       `db:"best_word_score" json:"bestWordScore"`
	BestWordDate  *time.Time `db:"best_word_date" json:"bestWordDate"`
	// The best game score achieved by the user and the date it was achieved
	BestGameScore *int       `db:"best_game_score" json:"bestGameScore"`
	BestGameDate  *time.Time `db:"best_game_date" json:"bestGameDate"`
	// Current and longest win streaks of the user
	CurrentWinStreak int `db:"current_win_streak" json:"currentWinStreak"`
	LongestWinStreak int `db:"longest_win_streak" json:"longestWinStreak"`
	// Total number of bingos achieved by the user
	Bingos int `db:"bingos" json:"bingos"`
	// Total number of points scored by the user across all games
	TotalPoints int64 `db:"total_points" json:"totalPoints"`
	// Total amount of words played by the user
	TotalWordsPlayed int `db:"total_words_played" json:"totalWordsPlayed"`
}

func (SchmubbleStatistics) TableName() string {
	return "schmubble_statistics"
}

func (SchmubbleStatistics) Indexes() []db.Index {
	return []db.Index{}
}

type SchmubbleGameWithCreator struct {
	SchmubbleGame
	Creator UserProfile `db:"creator" json:"creator"`
}
