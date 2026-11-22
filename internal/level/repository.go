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
	Language string
	Level    int
	Score    int
	// The best move as board.EncodeTilePlacements().
	Placements string
	Attempts   int
	// When the best move was played.
	AchievedAt time.Time
	// When the score changed for the last time, also by an attempt that did
	// not beat it.
	ChangedAt time.Time
}

// Played is a valid move in a level, ready to be recorded.
type Played struct {
	Language string
	Level    int
	Score    int
	// The move as board.EncodeTilePlacements().
	Placements string
	// When the player made the move. Of equal scores the earlier is kept.
	PlayedAt time.Time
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
	Record(ctx context.Context, userID int64, p Played, now time.Time) (before *Score, after Score, err error)
	// RecordSynced records a move played offline like Record, once per
	// attemptID. For an attempt recorded before, duplicate is true and
	// nothing changes.
	RecordSynced(ctx context.Context, userID int64, attemptID string, p Played, now time.Time) (duplicate bool, after Score, err error)
	// ChangedSince lists up to limit scores of userID in every language that
	// changed after since, oldest change first.
	ChangedSince(ctx context.Context, userID int64, since time.Time, limit int) ([]Score, error)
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

func (r *SQLRepository) Record(ctx context.Context, userID int64, p Played, now time.Time) (*Score, Score, error) {
	var before *Score
	var after Score
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		var err error
		if before, err = get(ctx, q, userID, p.Language, p.Level); err != nil {
			return err
		}
		after, err = record(ctx, q, userID, p, now)
		return err
	})
	return before, after, err
}

func (r *SQLRepository) RecordSynced(ctx context.Context, userID int64, attemptID string, p Played, now time.Time) (bool, Score, error) {
	var duplicate bool
	var after Score
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		n, err := q.CreateLevelAttempt(ctx, store.CreateLevelAttemptParams{
			AttemptID:  attemptID,
			UserID:     userID,
			Language:   p.Language,
			Level:      int64(p.Level),
			Score:      int64(p.Score),
			PlayedAt:   p.PlayedAt,
			ReceivedAt: now,
		})
		if err != nil {
			return fmt.Errorf("create level attempt: %w", err)
		}
		if n == 0 {
			duplicate = true
			best, err := get(ctx, q, userID, p.Language, p.Level)
			if err != nil {
				return err
			}
			if best != nil {
				after = *best
			}
			return nil
		}
		after, err = record(ctx, q, userID, p, now)
		return err
	})
	return duplicate, after, err
}

func (r *SQLRepository) ChangedSince(ctx context.Context, userID int64, since time.Time, limit int) ([]Score, error) {
	rows, err := r.st.ListLevelScoresChangedSince(ctx, store.ListLevelScoresChangedSinceParams{UserID: userID, Since: since, Max: int64(limit)})
	if err != nil {
		return nil, fmt.Errorf("list changed level scores: %w", err)
	}
	scores := make([]Score, len(rows))
	for i, row := range rows {
		scores[i] = fromStore(row)
	}
	return scores, nil
}

func record(ctx context.Context, q *store.Queries, userID int64, p Played, now time.Time) (Score, error) {
	row, err := q.RecordLevelScore(ctx, store.RecordLevelScoreParams{
		UserID:     userID,
		Language:   p.Language,
		Level:      int64(p.Level),
		Score:      int64(p.Score),
		Placements: p.Placements,
		Now:        now,
		PlayedAt:   p.PlayedAt,
	})
	if err != nil {
		return Score{}, fmt.Errorf("record level score: %w", err)
	}
	return fromStore(row), nil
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
		Language:   row.Language,
		Level:      int(row.Level),
		Score:      int(row.Score),
		Placements: row.Placements,
		Attempts:   int(row.Attempts),
		AchievedAt: row.PlayedAt,
		ChangedAt:  row.ChangedAt,
	}
}
