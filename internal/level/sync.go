package level

// This file syncs levels played offline. A client keeps the moves it made
// without a connection and sends them later, each with an id it chose, the
// position it played and the dictionary it checked the move with. The server
// checks every move again with exactly that dictionary: a word that was
// valid when the move was played stays valid, even when a newer dictionary
// dropped it. Best scores merge by maximum, so the order in which devices
// sync does not matter.

import (
	"context"
	"errors"
	"time"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
)

const (
	// MaxSyncAttempts is the most attempts one sync request may carry.
	MaxSyncAttempts = 100
	// DictionaryGracePeriod is how long moves checked with a replaced
	// dictionary are still accepted after it was replaced.
	DictionaryGracePeriod = 90 * 24 * time.Hour
	// MaxScoreChanges is the most score changes one request returns.
	MaxScoreChanges = 500
)

// Rejection codes of synced attempts. Invalid moves use the placement codes
// of pkg/rules instead.
const (
	CodeLanguageNotFound   = "language_not_found"
	CodeLevelNotFound      = "level_not_found"
	CodePositionChanged    = "position_changed"
	CodeDictionaryUnknown  = "dictionary_unknown"
	CodeDictionaryExpired  = "dictionary_expired"
	CodeInvalidAttemptTime = "invalid_played_at"
)

// SyncStatus is the outcome of a synced attempt.
type SyncStatus string

const (
	// SyncAccepted means the attempt was checked and counted.
	SyncAccepted SyncStatus = "accepted"
	// SyncDuplicate means the attempt was synced before and is not counted
	// again.
	SyncDuplicate SyncStatus = "duplicate"
	// SyncRejected means the attempt was not counted, Code tells why.
	SyncRejected SyncStatus = "rejected"
)

// OfflineAttempt is a move a client made in a level without a connection.
type OfflineAttempt struct {
	// Chosen by the client, unique per attempt (a UUID).
	ID       string
	Language string
	Level    int
	// Content id of the position the client played, see pkg/level.
	PositionID string
	// Content id of the dictionary the client checked the move with.
	DictionaryID string
	Placements   []game.PlacementInput
	// When the move was made, by the clock of the device.
	PlayedAt time.Time
}

// SyncResult is the outcome of one OfflineAttempt.
type SyncResult struct {
	ID     string
	Status SyncStatus
	// Why the attempt was rejected.
	Code string
	// Word that made the move invalid, for rules.CodeInvalidWord.
	Word string
	// Score and medal of the move as computed by the server, zero for
	// rejected attempts.
	Score int
	Medal string
	// The best move of the player in the level after the attempt, nil when
	// the player has none.
	Best *Best
	// XP paid out because the best move reached a better medal.
	XPEarned int
}

// ScoreChange is the best move of a player in a level that changed.
type ScoreChange struct {
	Language string
	Level    int
	Best     Best
	// When the change happened, the cursor for the next request.
	ChangedAt time.Time
}

// Sync checks and records moves played offline. Each attempt gets its own
// result, a rejected attempt does not stop the others.
func (s *Service) Sync(ctx context.Context, userID int64, attempts []OfflineAttempt) ([]SyncResult, error) {
	if len(attempts) > MaxSyncAttempts {
		return nil, apperr.Invalid("too_many_attempts", "send at most 100 attempts at once")
	}
	now := s.now()
	results := make([]SyncResult, len(attempts))
	for i, a := range attempts {
		r, err := s.syncOne(ctx, userID, a, now)
		if err != nil {
			return nil, err
		}
		results[i] = r
	}
	return results, nil
}

func (s *Service) syncOne(ctx context.Context, userID int64, a OfflineAttempt, now time.Time) (SyncResult, error) {
	reject := func(code, word string) (SyncResult, error) {
		return SyncResult{ID: a.ID, Status: SyncRejected, Code: code, Word: word}, nil
	}

	code := language.Code(a.Language)
	if _, err := languages.GetLanguage(code); err != nil {
		return reject(CodeLanguageNotFound, "")
	}
	l, err := levels.Get(a.Language, a.Level)
	if err != nil {
		return reject(CodeLevelNotFound, "")
	}
	if a.PositionID != l.PositionID {
		return reject(CodePositionChanged, "")
	}
	// A device clock may be a little ahead, but a move cannot be played in
	// the future of the server.
	if a.PlayedAt.IsZero() || a.PlayedAt.After(now.Add(time.Minute)) {
		return reject(CodeInvalidAttemptTime, "")
	}
	playedAt := a.PlayedAt.UTC()
	if playedAt.After(now) {
		playedAt = now
	}

	lang, err := languages.GetLanguageWithDictionary(code, a.DictionaryID)
	if errors.Is(err, languages.ErrDictionaryNotFound) {
		return reject(CodeDictionaryUnknown, "")
	}
	if err != nil {
		return SyncResult{}, err
	}
	if superseded, ok := languages.Superseded(code, a.DictionaryID); ok && now.Sub(superseded) > DictionaryGracePeriod {
		return reject(CodeDictionaryExpired, "")
	}

	b, rack, err := l.Position()
	if err != nil {
		return SyncResult{}, err
	}
	placements, result, err := rules.Evaluate(lang, b, rack, a.Placements)
	var invalid *rules.InvalidMove
	if errors.As(err, &invalid) {
		return reject(invalid.Code, invalid.Word)
	}
	if err != nil {
		return SyncResult{}, err
	}

	rec, err := s.repo.RecordSynced(ctx, userID, a.ID, Played{
		Language:   a.Language,
		Level:      a.Level,
		PositionID: l.PositionID,
		Score:      result.Score,
		Placements: board.EncodeTilePlacements(placements),
		PlayedAt:   playedAt,
		Thresholds: l.Thresholds,
	}, now)
	if err != nil {
		return SyncResult{}, err
	}
	r := SyncResult{
		ID:       a.ID,
		Status:   SyncAccepted,
		Score:    result.Score,
		Medal:    string(l.Thresholds.Medal(result.Score)),
		XPEarned: rec.XP,
	}
	if rec.Duplicate {
		r.Status = SyncDuplicate
	}
	if rec.After.Attempts > 0 {
		r.Best = toBest(l, rec.After)
	}
	return r, nil
}

// ScoreChanges is a page of changed best moves.
type ScoreChanges struct {
	Changes []ScoreChange
	// Since of the next request: the time of the last change looked at, or
	// the since of this request when nothing changed.
	Cursor time.Time
	// Whether more changes are waiting after Cursor.
	More bool
}

// ScoresSince returns the best moves of userID in every language that
// changed after since, oldest change first, at most MaxScoreChanges. A
// client passes Cursor as since of its next request while More is set.
func (s *Service) ScoresSince(ctx context.Context, userID int64, since time.Time) (ScoreChanges, error) {
	scores, err := s.repo.ChangedSince(ctx, userID, since, MaxScoreChanges)
	if err != nil {
		return ScoreChanges{}, err
	}
	page := ScoreChanges{Changes: make([]ScoreChange, 0, len(scores)), Cursor: since, More: len(scores) >= MaxScoreChanges}
	for _, sc := range scores {
		page.Cursor = sc.ChangedAt
		l, err := levels.Get(sc.Language, sc.Level)
		if err != nil {
			// A score of a level that is no longer published.
			continue
		}
		page.Changes = append(page.Changes, ScoreChange{
			Language:  sc.Language,
			Level:     sc.Level,
			Best:      *toBest(l, sc),
			ChangedAt: sc.ChangedAt,
		})
	}
	return page, nil
}
