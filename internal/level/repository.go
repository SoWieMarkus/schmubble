package level

import (
	"context"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/user"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
)

// Score is the stored best move of a player in a level.
type Score struct {
	Language string
	Level    int
	// Content id of the position the move was played on, empty for scores
	// recorded before positions were stored.
	PositionID string
	Score      int
	// The best move as board.EncodeTilePlacements().
	Placements string
	Attempts   int
	// When the best move was played.
	AchievedAt time.Time
	// When the score changed for the last time, also by an attempt that did
	// not beat it.
	ChangedAt time.Time
	// The highest medal paid out as XP, nil when not paid out yet.
	rewarded *string
}

// Played is a valid move in a level, ready to be recorded.
type Played struct {
	Language string
	Level    int
	// Content id of the position the move was played on. A stored move of
	// another position is replaced, not merged.
	PositionID string
	Score      int
	// The move as board.EncodeTilePlacements().
	Placements string
	// When the player made the move. Of equal scores the earlier is kept.
	PlayedAt time.Time
	// Thresholds of the level, to pay out XP for a better medal.
	Thresholds pkglevel.Thresholds
}

// Recorded is the outcome of recording a move.
type Recorded struct {
	// The best score before the attempt, nil on the first attempt. Only set
	// by Record.
	Before *Score
	// The best score after the attempt. Zero when a duplicate synced attempt
	// finds no score.
	After Score
	// Set by RecordSynced for an attempt recorded before.
	Duplicate bool
	// XP paid out because the best move reached a better medal.
	XP int
}

// MedalOf returns the medal of a score in a level. ok is false when the level
// is not published.
type MedalOf func(language string, level, score int) (medal pkglevel.Medal, ok bool)

// Entry is the best move of a player in a level with the player.
type Entry struct {
	User  user.User
	Score Score
}

type Repository interface {
	List(ctx context.Context, userID int64, code string) (map[int]Score, error)
	Get(ctx context.Context, userID int64, code string, number int) (*Score, error)
	// Record counts an attempt and keeps the better move. When the best move
	// reaches a better medal than ever paid out, the difference is paid in
	// XP in the same transaction.
	Record(ctx context.Context, userID int64, p Played, now time.Time) (Recorded, error)
	// RecordSynced records a move played offline like Record, once per
	// attemptID. For an attempt recorded before, Duplicate is set and
	// nothing changes.
	RecordSynced(ctx context.Context, userID int64, attemptID string, p Played, now time.Time) (Recorded, error)
	// RewardUnpaid pays out XP for up to limit scores recorded before
	// XP existed. It returns how many scores it looked at.
	RewardUnpaid(ctx context.Context, limit int, medalOf MedalOf) (int, error)
	// ChangedSince lists up to limit scores of userID in every language that
	// changed after since, oldest change first.
	ChangedSince(ctx context.Context, userID int64, since time.Time, limit int) ([]Score, error)
	// Leaderboard lists the best moves of userID and their friends on
	// position positionID, best first.
	Leaderboard(ctx context.Context, userID int64, code string, number int, positionID string) ([]Entry, error)
	// Prune drops scores of positions that are no longer played. positions
	// holds the current position of every published level by language and
	// number. A score recorded before positions were stored is kept, and
	// gets the current position, when fits says its move can be played on
	// the current position. It returns how many scores were kept and how
	// many dropped.
	Prune(ctx context.Context, positions map[string][]string, fits Fits) (kept, dropped int, err error)
}

// Fits reports whether a stored best move can be played on the current
// position of its level.
type Fits func(sc Score) bool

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

func (r *SQLRepository) Record(ctx context.Context, userID int64, p Played, now time.Time) (Recorded, error) {
	var rec Recorded
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		var err error
		if rec.Before, err = get(ctx, q, userID, p.Language, p.Level); err != nil {
			return err
		}
		rec.After, rec.XP, err = record(ctx, q, userID, p, now)
		return err
	})
	if err != nil {
		return Recorded{}, err
	}
	return rec, nil
}

func (r *SQLRepository) RecordSynced(ctx context.Context, userID int64, attemptID string, p Played, now time.Time) (Recorded, error) {
	var rec Recorded
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		n, err := q.CreateLevelAttempt(ctx, store.CreateLevelAttemptParams{
			AttemptID:  attemptID,
			UserID:     userID,
			Language:   p.Language,
			Level:      int64(p.Level),
			PositionID: p.PositionID,
			Score:      int64(p.Score),
			PlayedAt:   p.PlayedAt,
			ReceivedAt: now,
		})
		if err != nil {
			return fmt.Errorf("create level attempt: %w", err)
		}
		if n == 0 {
			rec.Duplicate = true
			best, err := get(ctx, q, userID, p.Language, p.Level)
			if err != nil {
				return err
			}
			if best != nil {
				rec.After = *best
			}
			return nil
		}
		rec.After, rec.XP, err = record(ctx, q, userID, p, now)
		return err
	})
	if err != nil {
		return Recorded{}, err
	}
	return rec, nil
}

func (r *SQLRepository) RewardUnpaid(ctx context.Context, limit int, medalOf MedalOf) (int, error) {
	var n int
	err := r.st.InTx(ctx, func(q *store.Queries) error {
		rows, err := q.ListUnrewardedLevelScores(ctx, int64(limit))
		if err != nil {
			return fmt.Errorf("list unrewarded level scores: %w", err)
		}
		n = len(rows)
		for _, row := range rows {
			medal, ok := medalOf(row.Language, int(row.Level), int(row.Score))
			if !ok {
				// The level is gone, nothing to pay. The score is still
				// marked, so it is not looked at again.
				medal = pkglevel.MedalNone
			}
			if _, err := reward(ctx, q, row.UserID, fromStore(row), medal); err != nil {
				return err
			}
		}
		return nil
	})
	return n, err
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

// record stores an attempt and pays out XP for a better medal of the best
// move.
func record(ctx context.Context, q *store.Queries, userID int64, p Played, now time.Time) (Score, int, error) {
	row, err := q.RecordLevelScore(ctx, store.RecordLevelScoreParams{
		UserID:     userID,
		Language:   p.Language,
		Level:      int64(p.Level),
		PositionID: p.PositionID,
		Score:      int64(p.Score),
		Placements: p.Placements,
		Now:        now,
		PlayedAt:   p.PlayedAt,
	})
	if err != nil {
		return Score{}, 0, fmt.Errorf("record level score: %w", err)
	}
	after := fromStore(row)
	xp, err := reward(ctx, q, userID, after, p.Thresholds.Medal(after.Score))
	if err != nil {
		return Score{}, 0, err
	}
	return after, xp, nil
}

// reward pays userID the XP of medal in the level of sc minus the XP
// paid out for it before, and remembers the better medal as paid.
func reward(ctx context.Context, q *store.Queries, userID int64, sc Score, medal pkglevel.Medal) (int, error) {
	paid := pkglevel.MedalNone
	if sc.rewarded != nil {
		paid = pkglevel.Medal(*sc.rewarded)
	}
	next, xp := pkglevel.Reward(paid, medal)
	if sc.rewarded != nil && xp == 0 {
		return 0, nil
	}
	if err := q.SetLevelScoreRewardedMedal(ctx, store.SetLevelScoreRewardedMedalParams{
		RewardedMedal: new(string(next)),
		UserID:        userID,
		Language:      sc.Language,
		Level:         int64(sc.Level),
	}); err != nil {
		return 0, fmt.Errorf("set rewarded medal: %w", err)
	}
	if xp > 0 {
		if err := q.AddUserXP(ctx, store.AddUserXPParams{Amount: int64(xp), ID: userID}); err != nil {
			return 0, fmt.Errorf("add xp: %w", err)
		}
	}
	return xp, nil
}

func (r *SQLRepository) Leaderboard(ctx context.Context, userID int64, code string, number int, positionID string) ([]Entry, error) {
	rows, err := r.st.ListLevelLeaderboard(ctx, store.ListLevelLeaderboardParams{UserID: userID, Language: code, Level: int64(number), PositionID: positionID})
	if err != nil {
		return nil, fmt.Errorf("list level leaderboard: %w", err)
	}
	entries := make([]Entry, len(rows))
	for i, row := range rows {
		entries[i] = Entry{User: user.FromStore(row.User), Score: fromStore(row.LevelScore)}
	}
	return entries, nil
}

// pruneBatch is how many stale scores Prune handles per transaction.
const pruneBatch = 500

func (r *SQLRepository) Prune(ctx context.Context, positions map[string][]string, fits Fits) (kept, dropped int, err error) {
	// Written from scratch, so a level that is no longer published has no
	// position and its scores are left alone.
	err = r.st.InTx(ctx, func(q *store.Queries) error {
		if err := q.ClearLevelPositions(ctx); err != nil {
			return fmt.Errorf("clear level positions: %w", err)
		}
		for code, list := range positions {
			for i, id := range list {
				if err := q.SetLevelPosition(ctx, store.SetLevelPositionParams{Language: code, Level: int64(i + 1), PositionID: id}); err != nil {
					return fmt.Errorf("set level position: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	for {
		var n int
		err := r.st.InTx(ctx, func(q *store.Queries) error {
			rows, err := q.ListStaleLevelScores(ctx, pruneBatch)
			if err != nil {
				return fmt.Errorf("list stale level scores: %w", err)
			}
			n = len(rows)
			for _, row := range rows {
				sc := fromStore(row)
				current := positions[sc.Language][sc.Level-1]
				if sc.PositionID == "" && fits(sc) {
					if err := q.SetLevelScorePosition(ctx, store.SetLevelScorePositionParams{
						PositionID: current, UserID: row.UserID, Language: sc.Language, Level: row.Level,
					}); err != nil {
						return fmt.Errorf("set level score position: %w", err)
					}
					kept++
					continue
				}
				if err := q.DeleteLevelScore(ctx, store.DeleteLevelScoreParams{
					UserID: row.UserID, Language: sc.Language, Level: row.Level,
				}); err != nil {
					return fmt.Errorf("delete level score: %w", err)
				}
				dropped++
			}
			return nil
		})
		if err != nil {
			return kept, dropped, err
		}
		// Every row looked at either got the current position or is gone,
		// so the next batch starts with new rows.
		if n < pruneBatch {
			return kept, dropped, nil
		}
	}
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
		PositionID: row.PositionID,
		Score:      int(row.Score),
		Placements: row.Placements,
		Attempts:   int(row.Attempts),
		AchievedAt: row.PlayedAt,
		ChangedAt:  row.ChangedAt,
		rewarded:   row.RewardedMedal,
	}
}
