package level

import (
	"context"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

// Score is the stored best move of a player in a level.
type Score struct {
	Level int
	Score int
	// The best move as board.EncodeTilePlacements().
	Placements string
	Attempts   int
	// When the best score was reached.
	AchievedAt time.Time
}

// Entry is the best move of a player in a level with the player.
type Entry struct {
	User  user.User
	Score Score
}

type Repository interface {
	List(ctx context.Context, userID int64, code string) (map[int]Score, error)
	Get(ctx context.Context, userID int64, code string, number int) (*Score, error)
	// Record counts an attempt and keeps the better move. It returns the best
	// score before and after the attempt; before is nil on the first attempt.
	Record(ctx context.Context, userID int64, code string, number, score int, placements string, now time.Time) (before *Score, after Score, err error)
	// Leaderboard lists the best moves of userID and their friends, best first.
	Leaderboard(ctx context.Context, userID int64, code string, number int) ([]Entry, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) List(ctx context.Context, userID int64, code string) (map[int]Score, error) {
	rows, err := r.st.ListLevelScores(ctx, store.ListLevelScoresParams{UserID: userID, Language: code})
	if err != nil {
		return nil, fmt.Errorf("list level scores: %w", err)
	}
	scores := make(map[int]Score, len(rows))
	for _, row := range rows {
		scores[int(row.Level)] = fromStore(row)
	}
	return scores, nil
}

func (r *SQLRepository) Get(ctx context.Context, userID int64, code string, number int) (*Score, error) {
	return get(ctx, r.st.Queries, userID, code, number)
}

func (r *SQLRepository) Record(ctx context.Context, userID int64, code string, number, score int, placements string, now time.Time) (*Score, Score, error) {
	var before *Score
	var after Score
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		var err error
		if before, err = get(ctx, q, userID, code, number); err != nil {
			return err
		}
		row, err := q.RecordLevelScore(ctx, store.RecordLevelScoreParams{
			UserID:     userID,
			Language:   code,
			Level:      int64(number),
			Score:      int64(score),
			Placements: placements,
			Now:        now,
		})
		if err != nil {
			return fmt.Errorf("record level score: %w", err)
		}
		after = fromStore(row)
		return nil
	})
	return before, after, err
}

func (r *SQLRepository) Leaderboard(ctx context.Context, userID int64, code string, number int) ([]Entry, error) {
	rows, err := r.st.ListLevelLeaderboard(ctx, store.ListLevelLeaderboardParams{UserID: userID, Language: code, Level: int64(number)})
	if err != nil {
		return nil, fmt.Errorf("list level leaderboard: %w", err)
	}
	entries := make([]Entry, len(rows))
	for i, row := range rows {
		entries[i] = Entry{User: user.FromStore(row.User), Score: fromStore(row.LevelScore)}
	}
	return entries, nil
}

func get(ctx context.Context, q *store.Queries, userID int64, code string, number int) (*Score, error) {
	row, err := q.GetLevelScore(ctx, store.GetLevelScoreParams{UserID: userID, Language: code, Level: int64(number)})
	if store.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get level score: %w", err)
	}
	s := fromStore(row)
	return &s, nil
}

func fromStore(row store.LevelScore) Score {
	return Score{
		Level:      int(row.Level),
		Score:      int(row.Score),
		Placements: row.Placements,
		Attempts:   int(row.Attempts),
		AchievedAt: row.UpdatedAt,
	}
}
