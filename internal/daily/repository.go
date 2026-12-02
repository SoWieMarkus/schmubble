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

// UserDay is a day a user played the daily challenge.
type UserDay struct {
	UserID int64
	Day    time.Time
}

// Payout is the XP a user got for a day, paid by one language.
type Payout struct {
	Day      time.Time
	Language string
	XP       int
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
	// UnpaidDays lists up to limit days before today that users played and
	// got no XP for yet, oldest first.
	UnpaidDays(ctx context.Context, today time.Time, limit int) ([]UserDay, error)
	// UnpaidDaysOf is UnpaidDays for a single user.
	UnpaidDaysOf(ctx context.Context, userID int64, today time.Time) ([]time.Time, error)
	// Pay records the XP of a day and adds it to the user once. It reports
	// whether this call paid it.
	Pay(ctx context.Context, userID int64, p Payout, now time.Time) (bool, error)
	// Payouts lists the XP userID got on days.
	Payouts(ctx context.Context, userID int64, days []time.Time) ([]Payout, error)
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

func (r *SQLRepository) UnpaidDays(ctx context.Context, today time.Time, limit int) ([]UserDay, error) {
	rows, err := r.st.ListUnpaidDailyDays(ctx, store.ListUnpaidDailyDaysParams{Today: pkgdaily.FormatDate(today), Lim: int64(limit)})
	if err != nil {
		return nil, fmt.Errorf("list unpaid daily days: %w", err)
	}
	out := make([]UserDay, 0, len(rows))
	for _, row := range rows {
		d, err := pkgdaily.ParseDate(row.Day)
		if err != nil {
			return nil, fmt.Errorf("parse daily day %q: %w", row.Day, err)
		}
		out = append(out, UserDay{UserID: row.UserID, Day: d})
	}
	return out, nil
}

func (r *SQLRepository) UnpaidDaysOf(ctx context.Context, userID int64, today time.Time) ([]time.Time, error) {
	rows, err := r.st.ListUnpaidDailyDaysOfUser(ctx, store.ListUnpaidDailyDaysOfUserParams{UserID: userID, Today: pkgdaily.FormatDate(today)})
	if err != nil {
		return nil, fmt.Errorf("list unpaid daily days: %w", err)
	}
	out := make([]time.Time, 0, len(rows))
	for _, s := range rows {
		d, err := pkgdaily.ParseDate(s)
		if err != nil {
			return nil, fmt.Errorf("parse daily day %q: %w", s, err)
		}
		out = append(out, d)
	}
	return out, nil
}

func (r *SQLRepository) Pay(ctx context.Context, userID int64, p Payout, now time.Time) (bool, error) {
	paid := false
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		n, err := q.CreateDailyXP(ctx, store.CreateDailyXPParams{
			UserID:   userID,
			Day:      pkgdaily.FormatDate(p.Day),
			Language: p.Language,
			Xp:       int64(p.XP),
			PaidAt:   now,
		})
		if err != nil {
			return fmt.Errorf("create daily xp: %w", err)
		}
		if n == 0 {
			return nil
		}
		paid = true
		if p.XP == 0 {
			return nil
		}
		if err := q.AddUserXP(ctx, store.AddUserXPParams{Amount: int64(p.XP), ID: userID}); err != nil {
			return fmt.Errorf("add user xp: %w", err)
		}
		return nil
	})
	return paid, err
}

func (r *SQLRepository) Payouts(ctx context.Context, userID int64, days []time.Time) ([]Payout, error) {
	formatted := make([]string, len(days))
	for i, d := range days {
		formatted[i] = pkgdaily.FormatDate(d)
	}
	rows, err := r.st.ListDailyXPOfDays(ctx, store.ListDailyXPOfDaysParams{UserID: userID, Days: formatted})
	if err != nil {
		return nil, fmt.Errorf("list daily xp: %w", err)
	}
	out := make([]Payout, 0, len(rows))
	for _, row := range rows {
		d, _ := pkgdaily.ParseDate(row.Day)
		out = append(out, Payout{Day: d, Language: row.Language, XP: int(row.Xp)})
	}
	return out, nil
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
