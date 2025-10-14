package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type Statistics struct {
	// The ID of the user these statistics belong to
	UserID int64 `db:"user_id,primarykey"`
	// Total number of games played by the user
	GamesPlayed int `db:"games_played"`
	// Total number of games won by the user
	GamesWon int `db:"games_won"`
	// Total number of games lost by the user
	GamesLost int `db:"games_lost"`
	// Total number of games that ended in a draw
	GamesDrawn int `db:"games_drawn"`
	// Total number of games the user forfeited
	GamesForfeited int `db:"games_forfeited"`
	// The best word played by the user and its score
	BestWord      *string    `db:"best_word"`
	BestWordScore *int       `db:"best_word_score"`
	BestWordDate  *time.Time `db:"best_word_date"`
	// Average score per move made by the user
	AverageMoveScore float64 `db:"average_move_score"`
	// Average score per game played by the user
	AverageGameScore float64 `db:"average_game_score"`
	// The best game score achieved by the user and the date it was achieved
	BestGameScore *int       `db:"best_game_score"`
	BestGameDate  *time.Time `db:"best_game_date"`
	// Current and longest win streaks of the user
	CurrentWinStreak int `db:"current_win_streak"`
	LongestWinStreak int `db:"longest_win_streak"`
	// Total number of bingos achieved by the user
	Bingos int `db:"bingos"`
}

func (Statistics) TableName() string {
	return "statistics"
}

func (Statistics) Indexes() []db.Index {
	return []db.Index{}
}
