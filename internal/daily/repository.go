package daily

import (
	"context"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/user"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
)

// Score is the stored best move of a player in a challenge.
type Score struct {
	Language string
	Day      time.Time
	Score    int
	// The best move as board.EncodeTilePlacements().
	Placements string
	Attempts   int
	// When the best move was played.
	AchievedAt time.Time
}

// Played is a valid move in a challenge, ready to be recorded.
type Played struct {
	Language string
	Day      time.Time
	Score    int
	// The move as board.EncodeTilePlacements().
	Placements string
	PlayedAt   time.Time
}

// Standing is how a score compares to every player of a challenge.
type Standing struct {
	Players int
	// Players with a lower best score.
	Lower int
	// Players with a higher best score.
	Higher int
}

// Entry is the best move of a player in a challenge with the player.
type Entry struct {
	User  user.User
	Score Score
}

// Reward is an item a user earned.
type Reward struct {
	Kind   string
	Name   string
	Source string
}

type Repository interface {
	Get(ctx context.Context, userID int64, code string, day time.Time) (*Score, error)
	// OfDays returns the scores of userID on days in every language.
	OfDays(ctx context.Context, userID int64, days []time.Time) ([]Score, error)
	// Record counts an attempt and keeps the better move. It returns the
	// best score before (nil on the first attempt) and after.
	Record(ctx context.Context, userID int64, p Played, now time.Time) (before *Score, after Score, err error)
	// Days lists every day userID played in any language, oldest first.
	Days(ctx context.Context, userID int64) ([]time.Time, error)
	Standing(ctx context.Context, code string, day time.Time, score int) (Standing, error)
	// Leaderboard lists the best moves of userID and their friends, best first.
	Leaderboard(ctx context.Context, userID int64, code string, day time.Time) ([]Entry, error)
	// Award gives userID an item once. It reports whether it is new.
	Award(ctx context.Context, userID int64, r Reward, now time.Time) (bool, error)
	// Rewards lists the names of the items of kind userID earned.
	Rewards(ctx context.Context, userID int64, kind string) ([]string, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) Get(ctx context.Context, userID int64, code string, day time.Time) (*Score, error) {
	row, err := r.st.GetDailyScore(ctx, store.GetDailyScoreParams{UserID: userID, Language: code, Day: pkgdaily.FormatDate(day)})
	if store.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get daily score: %w", err)
	}
	s := fromStore(row)
	return &s, nil
}

func (r *SQLRepository) OfDays(ctx context.Context, userID int64, days []time.Time) ([]Score, error) {
	formatted := make([]string, len(days))
	for i, d := range days {
		formatted[i] = pkgdaily.FormatDate(d)
	}
	rows, err := r.st.ListDailyScoresOfDays(ctx, store.ListDailyScoresOfDaysParams{UserID: userID, Days: formatted})
	if err != nil {
		return nil, fmt.Errorf("list daily scores: %w", err)
	}
	scores := make([]Score, len(rows))
	for i, row := range rows {
		scores[i] = fromStore(row)
	}
	return scores, nil
}

func (r *SQLRepository) Record(ctx context.Context, userID int64, p Played, now time.Time) (*Score, Score, error) {
	var before *Score
	var after Score
	day := pkgdaily.FormatDate(p.Day)
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		row, err := q.GetDailyScore(ctx, store.GetDailyScoreParams{UserID: userID, Language: p.Language, Day: day})
		switch {
		case store.IsNotFound(err):
		case err != nil:
			return fmt.Errorf("get daily score: %w", err)
		default:
			s := fromStore(row)
			before = &s
		}
		row, err = q.RecordDailyScore(ctx, store.RecordDailyScoreParams{
			UserID:     userID,
			Language:   p.Language,
			Day:        day,
			Score:      int64(p.Score),
			Placements: p.Placements,
			PlayedAt:   p.PlayedAt,
			Now:        now,
		})
		if err != nil {
			return fmt.Errorf("record daily score: %w", err)
		}
		after = fromStore(row)
		return nil
	})
	if err != nil {
		return nil, Score{}, err
	}
	return before, after, nil
}

func (r *SQLRepository) Days(ctx context.Context, userID int64) ([]time.Time, error) {
	rows, err := r.st.ListDailyDays(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list daily days: %w", err)
	}
	out := make([]time.Time, 0, len(rows))
	for _, s := range rows {
		d, err := pkgdaily.ParseDate(s)
		if err != nil {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

func (r *SQLRepository) Standing(ctx context.Context, code string, day time.Time, score int) (Standing, error) {
	row, err := r.st.GetDailyStanding(ctx, store.GetDailyStandingParams{Language: code, Day: pkgdaily.FormatDate(day), Score: int64(score)})
	if err != nil {
		return Standing{}, fmt.Errorf("get daily standing: %w", err)
	}
	return Standing{Players: int(row.Players), Lower: int(row.Lower), Higher: int(row.Higher)}, nil
}

func (r *SQLRepository) Leaderboard(ctx context.Context, userID int64, code string, day time.Time) ([]Entry, error) {
	rows, err := r.st.ListDailyLeaderboard(ctx, store.ListDailyLeaderboardParams{UserID: userID, Language: code, Day: pkgdaily.FormatDate(day)})
	if err != nil {
		return nil, fmt.Errorf("list daily leaderboard: %w", err)
	}
	entries := make([]Entry, len(rows))
	for i, row := range rows {
		entries[i] = Entry{User: user.FromStore(row.User), Score: fromStore(row.DailyScore)}
	}
	return entries, nil
}

func (r *SQLRepository) Award(ctx context.Context, userID int64, rw Reward, now time.Time) (bool, error) {
	n, err := r.st.CreateUserReward(ctx, store.CreateUserRewardParams{
		UserID:    userID,
		Kind:      rw.Kind,
		Name:      rw.Name,
		Source:    rw.Source,
		AwardedAt: now,
	})
	if err != nil {
		return false, fmt.Errorf("create user reward: %w", err)
	}
	return n > 0, nil
}

func (r *SQLRepository) Rewards(ctx context.Context, userID int64, kind string) ([]string, error) {
	rows, err := r.st.ListUserRewards(ctx, store.ListUserRewardsParams{UserID: userID, Kind: kind})
	if err != nil {
		return nil, fmt.Errorf("list user rewards: %w", err)
	}
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Name
	}
	return names, nil
}

func fromStore(row store.DailyScore) Score {
	d, _ := pkgdaily.ParseDate(row.Day)
	return Score{
		Language:   row.Language,
		Day:        d,
		Score:      int(row.Score),
		Placements: row.Placements,
		Attempts:   int(row.Attempts),
		AchievedAt: row.PlayedAt,
	}
}
