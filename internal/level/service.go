// Package level serves the single player levels of assets/levels and keeps
// the best score of every player per level.
//
// A level is one move: the player gets a board with a few words on it and a
// rack, and the score of their move earns a medal (bronze, silver, gold or
// champion for the best possible move). The thresholds come with the level,
// see pkg/level. Moves are checked with the same rules as in a game.
package level

import (
	"context"
	"errors"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Best is the best move of a player in a level.
type Best struct {
	Score      int
	Medal      pkglevel.Medal
	Attempts   int
	Placements []board.TilePlacement
	AchievedAt time.Time
	// Content id of the position the move was played on.
	PositionID string
}

// Summary is a level in the list of levels with the player's best move.
type Summary struct {
	Level pkglevel.Level
	// Nil when the player has not played the level yet.
	Best *Best
}

// Detail is a level ready to be played.
type Detail struct {
	Summary
	Board *board.Board
	Rack  tiles.Rack
}

// Attempt is the outcome of a submitted move.
type Attempt struct {
	Score int
	Medal pkglevel.Medal
	Words []game.Word
	// Whether the move beat the previous best of the player.
	NewBest bool
	Best    Best
	// XP paid out because the best move reached a better medal.
	XPEarned int
}

// Ranking is a row of the leaderboard of a level among friends.
type Ranking struct {
	// 1 for the best score. Equal scores share a rank.
	Rank       int
	User       user.User
	Score      int
	Medal      pkglevel.Medal
	AchievedAt time.Time
	// Whether this is the requesting player.
	Me bool
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

// List returns the levels of a language with the best moves of userID.
func (s *Service) List(ctx context.Context, userID int64, code string) ([]Summary, error) {
	if _, err := lookupLanguage(code); err != nil {
		return nil, err
	}
	scores, err := s.repo.List(ctx, userID, code)
	if err != nil {
		return nil, err
	}
	list := levels.List(code)
	summaries := make([]Summary, len(list))
	for i, l := range list {
		summaries[i] = Summary{Level: l}
		if sc, ok := scores[l.Number]; ok {
			summaries[i].Best = toBest(l, sc)
		}
	}
	return summaries, nil
}

// Get returns a level with its position and the best move of userID.
func (s *Service) Get(ctx context.Context, userID int64, code string, number int) (*Detail, error) {
	l, _, b, rack, err := load(code, number)
	if err != nil {
		return nil, err
	}
	sc, err := s.repo.Get(ctx, userID, code, number)
	if err != nil {
		return nil, err
	}
	d := &Detail{Summary: Summary{Level: l}, Board: b, Rack: rack}
	if sc != nil {
		d.Best = toBest(l, *sc)
	}
	return d, nil
}

// Preview checks and scores a move without recording it.
func (s *Service) Preview(_ context.Context, code string, number int, input []game.PlacementInput) (game.Preview, error) {
	_, lang, b, rack, err := load(code, number)
	if err != nil {
		return game.Preview{}, err
	}
	_, result, err := game.Evaluate(lang, b, rack, input)
	var invalid *rules.InvalidMove
	if errors.As(err, &invalid) {
		return game.Preview{Valid: false, Words: []game.Word{}, Error: invalid}, nil
	}
	if err != nil {
		return game.Preview{}, err
	}
	return game.Preview{Valid: true, Score: result.Score, Words: game.WordsOf(result)}, nil
}

// Submit plays a move in a level and records it when it beats the best move
// of userID. Invalid moves are *rules.InvalidMove errors and do not count
// as an attempt.
func (s *Service) Submit(ctx context.Context, userID int64, code string, number int, input []game.PlacementInput) (Attempt, error) {
	l, lang, b, rack, err := load(code, number)
	if err != nil {
		return Attempt{}, err
	}
	placements, result, err := game.Evaluate(lang, b, rack, input)
	if err != nil {
		return Attempt{}, err
	}
	now := s.now()
	rec, err := s.repo.Record(ctx, userID, Played{
		Language:   code,
		Level:      number,
		PositionID: l.PositionID,
		Score:      result.Score,
		Placements: board.EncodeTilePlacements(placements),
		PlayedAt:   now,
		Thresholds: l.Thresholds,
	}, now)
	if err != nil {
		return Attempt{}, err
	}
	return Attempt{
		Score:    result.Score,
		Medal:    l.Thresholds.Medal(result.Score),
		Words:    game.WordsOf(result),
		NewBest:  rec.Before == nil || result.Score > rec.Before.Score,
		Best:     *toBest(l, rec.After),
		XPEarned: rec.XP,
	}, nil
}

// backfillBatch is how many scores Backfill pays out per transaction.
const backfillBatch = 500

// Backfill pays out XP once for every best move recorded before XP
// existed. It is safe to run on every start: paid scores are not looked at
// again. It returns how many scores it paid out.
func (s *Service) Backfill(ctx context.Context) (int, error) {
	medalOf := func(code string, number, score int) (pkglevel.Medal, bool) {
		l, err := levels.Get(code, number)
		if err != nil {
			return pkglevel.MedalNone, false
		}
		return l.Thresholds.Medal(score), true
	}
	total := 0
	for {
		n, err := s.repo.RewardUnpaid(ctx, backfillBatch, medalOf)
		if err != nil {
			return total, err
		}
		total += n
		if n < backfillBatch {
			return total, nil
		}
	}
}

// Prune drops the best moves of levels that got a new position under the
// same number (see tools/level_generator -replace): they were played on
// another board and say nothing about the current one. XP paid out for them
// stays with the players, and the new position pays out its medals again.
// Scores recorded before positions were stored are kept when their move
// still fits the current position. It is safe to run on every start: once
// every score carries the current position of its level, nothing changes.
func (s *Service) Prune(ctx context.Context) (kept, dropped int, err error) {
	positions := map[string][]string{}
	for _, code := range levels.Languages() {
		list := levels.List(code)
		ids := make([]string, len(list))
		for i, l := range list {
			ids[i] = l.PositionID
		}
		positions[code] = ids
	}
	return s.repo.Prune(ctx, positions, fitsCurrentPosition)
}

// fitsCurrentPosition reports whether the stored move of sc can be played
// on the current position of its level: every tile comes from the rack and
// lands on an empty cell. A replaced level has another board and rack, so a
// move of the old position practically never fits.
func fitsCurrentPosition(sc Score) bool {
	l, err := levels.Get(sc.Language, sc.Level)
	if err != nil {
		return false
	}
	b, rack, err := l.Position()
	if err != nil {
		return false
	}
	placements, err := board.DecodeTilePlacements(sc.Placements)
	if err != nil || len(placements) == 0 {
		return false
	}
	placed := make([]tiles.Tile, len(placements))
	for i, p := range placements {
		placed[i] = p.Tile
	}
	return rules.CheckRack(rack, placed) == nil && rules.CheckCells(b, placements) == nil
}

// Friends ranks the best moves of userID and their friends in a level. Only
// players who played the level are listed. The moves themselves stay
// private, so nobody can copy the solution of a friend.
func (s *Service) Friends(ctx context.Context, userID int64, code string, number int) ([]Ranking, error) {
	l, _, _, _, err := load(code, number)
	if err != nil {
		return nil, err
	}
	entries, err := s.repo.Leaderboard(ctx, userID, code, number, l.PositionID)
	if err != nil {
		return nil, err
	}
	ranking := make([]Ranking, len(entries))
	for i, e := range entries {
		rank := i + 1
		if i > 0 && e.Score.Score == entries[i-1].Score.Score {
			rank = ranking[i-1].Rank
		}
		ranking[i] = Ranking{
			Rank:       rank,
			User:       e.User,
			Score:      e.Score.Score,
			Medal:      l.Thresholds.Medal(e.Score.Score),
			AchievedAt: e.Score.AchievedAt,
			Me:         e.User.ID == userID,
		}
	}
	return ranking, nil
}

func lookupLanguage(code string) (*language.Language, error) {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return nil, meta.ErrLanguageNotFound
	}
	return lang, nil
}

// load finds a level and decodes its position.
func load(code string, number int) (pkglevel.Level, *language.Language, *board.Board, tiles.Rack, error) {
	lang, err := lookupLanguage(code)
	if err != nil {
		return pkglevel.Level{}, nil, nil, nil, err
	}
	l, err := levels.Get(code, number)
	if err != nil {
		return pkglevel.Level{}, nil, nil, nil, ErrNotFound
	}
	b, rack, err := l.Position()
	if err != nil {
		return pkglevel.Level{}, nil, nil, nil, err
	}
	return l, lang, b, rack, nil
}

func toBest(l pkglevel.Level, sc Score) *Best {
	// The move was valid when it was stored, a broken encoding only drops it
	// from the response.
	placements, err := board.DecodeTilePlacements(sc.Placements)
	if err != nil {
		placements = []board.TilePlacement{}
	}
	return &Best{
		Score:      sc.Score,
		Medal:      l.Thresholds.Medal(sc.Score),
		Attempts:   sc.Attempts,
		Placements: placements,
		AchievedAt: sc.AchievedAt,
		PositionID: sc.PositionID,
	}
}
