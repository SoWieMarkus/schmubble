// Package daily serves the daily challenges and keeps the best score of
// every player per challenge, their streak and the rewards of events.
//
// Every UTC day has one challenge per language, a single player position
// read from files on the server (see pkg/daily and DirSource). It is played
// like a level, but without medals: while the day runs, players see the
// score of their moves and nothing else. The best possible move, the
// standing among all players and the ranking among friends are revealed the
// day after. Playing one challenge a day, in any language, keeps the streak.
package daily

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	"github.com/SoWieMarkus/schmubble/assets/events"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Best is the best move of a player in a challenge.
type Best struct {
	Score      int
	Attempts   int
	Placements []board.TilePlacement
	AchievedAt time.Time
}

// EventDay is a day of an event: "Advent #1".
type EventDay struct {
	Event events.Event
	// 1 for the first day of the event.
	Day int
}

// Solution is the best possible move of a challenge, revealed the day after.
type Solution struct {
	Score      int
	Placements []board.TilePlacement
	Words      []string
}

// Result is how the player did among everyone, revealed the day after.
type Result struct {
	Players int
	// 1 for the best score, equal scores share a rank.
	Rank int
	// Percent of the other players with a lower best score.
	BetterThan int
	// Percent of all players who found the best possible move, at least 1.
	// Nil unless the player is one of them and not the only player.
	FoundBest *int
}

// Detail is a challenge ready to be played, or revealed once its day is over.
type Detail struct {
	Language string
	Day      time.Time
	Event    *EventDay
	Board    *board.Board
	Rack     tiles.Rack
	// Nil when the player did not play it.
	Best *Best
	// Whether the day is over. Only then Solution, Players and Result are set.
	Revealed bool
	Solution *Solution
	// Players of the challenge.
	Players int
	// Nil when the player did not play it.
	Result *Result
}

// Card is a challenge in the overview.
type Card struct {
	Language  string
	Day       time.Time
	Available bool
	Event     *EventDay
	Best      *Best
	// Score of the best possible move, only for days that are over.
	SolutionScore int
	// XP the day paid with this challenge, only for days that are over.
	XPEarned int
}

// EventInfo is the progress of the player in an event with its reward.
type EventInfo struct {
	EventProgress
	// Whether the player owns the skin of the event.
	Awarded bool
	// Whether the skin was awarded by this request.
	JustAwarded bool
}

// Overview is the daily page of a player.
type Overview struct {
	Today time.Time
	// When the next challenges start.
	NextAt     time.Time
	Challenges []Card
	Yesterday  []Card
	Streak     Streak
	Events     []EventInfo
}

// Calendar is a month of challenges that are over or run today.
type Calendar struct {
	// The first day of the month.
	Month time.Time
	// The day of the earliest challenge, today when there is none yet.
	First time.Time
	// The challenges of the month by day, then language.
	Days []Card
}

// Attempt is the outcome of a submitted move.
type Attempt struct {
	Score   int
	Words   []game.Word
	NewBest bool
	Best    Best
	// Skins awarded because the move completed an event.
	Awarded []string
}

// Ranking is a row of the leaderboard of a challenge among friends.
type Ranking struct {
	Rank  int
	User  user.User
	Score int
	// The tiles of the best move and its words, main word first. Both are
	// empty when the stored move does not fit the challenge.
	Placements []board.TilePlacement
	Words      []string
	AchievedAt time.Time
	Me         bool
}

// eventWindow is how long before and after an event the overview shows it.
const eventWindow = 7 * 24 * time.Hour

type Service struct {
	repo   Repository
	source Source
	now    func() time.Time
}

func NewService(repo Repository, source Source) *Service {
	return &Service{repo: repo, source: source, now: time.Now}
}

// WithClock replaces the clock, for tests.
func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

func (s *Service) today() time.Time {
	return pkgdaily.Today(s.now())
}

// Overview returns the challenges of today and yesterday in every language,
// the streak and the events around today. Completed events are rewarded.
func (s *Service) Overview(ctx context.Context, userID int64) (Overview, error) {
	today := s.today()
	yesterday := today.AddDate(0, 0, -1)
	// Days that are over pay their XP before they are shown.
	if err := s.PayOutUser(ctx, userID); err != nil {
		return Overview{}, err
	}
	payouts, err := s.repo.Payouts(ctx, userID, []time.Time{yesterday})
	if err != nil {
		return Overview{}, err
	}
	played, err := s.repo.Days(ctx, userID)
	if err != nil {
		return Overview{}, err
	}
	scores, err := s.repo.OfDays(ctx, userID, []time.Time{today, yesterday})
	if err != nil {
		return Overview{}, err
	}
	o := Overview{
		Today:  today,
		NextAt: today.AddDate(0, 0, 1),
		Streak: ComputeStreak(played, today, s.source.Has),
	}
	for _, code := range languageCodes() {
		o.Challenges = append(o.Challenges, s.card(code, today, scores, false))
		card := s.card(code, yesterday, scores, true)
		card.XPEarned = paidBy(payouts, code, yesterday)
		o.Yesterday = append(o.Yesterday, card)
	}
	o.Events, err = s.events(ctx, userID, played, today)
	if err != nil {
		return Overview{}, err
	}
	return o, nil
}

// Calendar returns the challenges of the month that starts on month, in every
// language, with the best moves of userID. Days to come are left out, and so
// are months before the first challenge.
func (s *Service) Calendar(ctx context.Context, userID int64, month time.Time) (Calendar, error) {
	today := s.today()
	first, ok := s.source.First()
	if !ok || first.After(today) {
		first = today
	}
	c := Calendar{Month: month, First: first, Days: []Card{}}
	// Only days that can have a challenge are looked up, the source remembers
	// every day it was asked for.
	days := []time.Time{}
	for day := month; day.Before(month.AddDate(0, 1, 0)); day = day.AddDate(0, 0, 1) {
		if !day.Before(first) && !day.After(today) {
			days = append(days, day)
		}
	}
	if len(days) == 0 {
		return c, nil
	}
	scores, err := s.repo.OfDays(ctx, userID, days)
	if err != nil {
		return Calendar{}, err
	}
	payouts, err := s.repo.Payouts(ctx, userID, days)
	if err != nil {
		return Calendar{}, err
	}
	codes := languageCodes()
	for _, day := range days {
		for _, code := range codes {
			card := s.card(code, day, scores, day.Before(today))
			if !card.Available {
				continue
			}
			card.XPEarned = paidBy(payouts, code, day)
			c.Days = append(c.Days, card)
		}
	}
	return c, nil
}

// CurrentMonth returns the first day of the month of today.
func (s *Service) CurrentMonth() time.Time {
	today := s.today()
	return today.AddDate(0, 0, 1-today.Day())
}

// paidBy is the XP the challenge of a language paid for a day.
func paidBy(payouts []Payout, code string, day time.Time) int {
	for _, p := range payouts {
		if p.Language == code && p.Day.Equal(day) {
			return p.XP
		}
	}
	return 0
}

func (s *Service) card(code string, day time.Time, scores []Score, revealed bool) Card {
	c := Card{Language: code, Day: day, Event: eventDay(day)}
	ch, err := s.source.Get(code, day)
	c.Available = err == nil
	if c.Available && revealed {
		c.SolutionScore = ch.Solution.Score
	}
	for _, sc := range scores {
		if sc.Language == code && sc.Day.Equal(day) {
			c.Best = toBest(sc)
		}
	}
	return c
}

// events grants the skins of completed events and returns the events
// around today.
func (s *Service) events(ctx context.Context, userID int64, played []time.Time, today time.Time) ([]EventInfo, error) {
	owned, err := s.repo.Rewards(ctx, userID, string(cosmetics.KindSkin))
	if err != nil {
		return nil, err
	}
	list := []EventInfo{}
	for _, e := range events.All() {
		p := ComputeEventProgress(e, played, today, s.source.Has)
		info := EventInfo{EventProgress: p, Awarded: e.Skin != "" && slices.Contains(owned, e.Skin)}
		if p.Status == EventCompleted && e.Skin != "" && !info.Awarded {
			if info.JustAwarded, err = s.award(ctx, userID, e); err != nil {
				return nil, err
			}
			info.Awarded = true
		}
		if today.Before(e.From.Add(-eventWindow)) || today.After(e.To.Add(eventWindow)) {
			continue
		}
		list = append(list, info)
	}
	return list, nil
}

func (s *Service) award(ctx context.Context, userID int64, e events.Event) (bool, error) {
	return s.repo.Award(ctx, userID, Reward{Kind: string(cosmetics.KindSkin), Name: e.Skin, Source: "event:" + e.ID}, s.now().UTC())
}

// Get returns the challenge of a language on a day with the best move of
// userID. Challenges of days to come do not exist yet, the solution and the
// standing of days that are over are revealed.
func (s *Service) Get(ctx context.Context, userID int64, code string, day time.Time) (*Detail, error) {
	ch, _, b, rack, err := s.load(code, day)
	if err != nil {
		return nil, err
	}
	sc, err := s.repo.Get(ctx, userID, code, day)
	if err != nil {
		return nil, err
	}
	d := &Detail{Language: code, Day: day, Event: eventDay(day), Board: b, Rack: rack}
	if sc != nil {
		d.Best = toBest(*sc)
	}
	if !day.Before(s.today()) {
		return d, nil
	}
	d.Revealed = true
	placements, err := ch.SolutionPlacements()
	if err != nil {
		return nil, err
	}
	d.Solution = &Solution{Score: ch.Solution.Score, Placements: placements, Words: ch.Solution.Words}
	score := 0
	if sc != nil {
		score = sc.Score
	}
	st, err := s.repo.Standing(ctx, code, day, score)
	if err != nil {
		return nil, err
	}
	d.Players = st.Players
	if sc != nil {
		d.Result = &Result{Players: st.Players, Rank: st.Higher + 1, BetterThan: betterThan(st)}
		if sc.Score >= ch.Solution.Score {
			d.Result.FoundBest = foundBest(st)
		}
	}
	return d, nil
}

// betterThan is the percent of the other players with a lower score.
func betterThan(st Standing) int {
	others := st.Players - 1
	if others <= 0 {
		return 100
	}
	return int(math.Floor(100 * float64(st.Lower) / float64(others)))
}

// foundBest is the percent of all players who share the top score st belongs
// to. Rounding never turns a few into 0 or almost all into 100. It is nil for
// the only player, who has nobody to compare with.
func foundBest(st Standing) *int {
	if st.Players <= 1 {
		return nil
	}
	found := st.Players - st.Lower
	percent := max(1, int(math.Round(100*float64(found)/float64(st.Players))))
	if found < st.Players {
		percent = min(percent, 99)
	}
	return &percent
}

// Preview checks and scores a move in the challenge of today without
// recording it.
func (s *Service) Preview(_ context.Context, code string, day time.Time, input []game.PlacementInput) (game.Preview, error) {
	if err := s.open(day); err != nil {
		return game.Preview{}, err
	}
	_, lang, b, rack, err := s.load(code, day)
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

// Submit plays a move in the challenge of today and keeps it when it beats
// the best move of userID. A challenge can be played any number of times
// while its day runs. Invalid moves are *rules.InvalidMove errors.
func (s *Service) Submit(ctx context.Context, userID int64, code string, day time.Time, input []game.PlacementInput) (Attempt, error) {
	if err := s.open(day); err != nil {
		return Attempt{}, err
	}
	_, lang, b, rack, err := s.load(code, day)
	if err != nil {
		return Attempt{}, err
	}
	placements, result, err := game.Evaluate(lang, b, rack, input)
	if err != nil {
		return Attempt{}, err
	}
	now := s.now().UTC()
	before, after, err := s.repo.Record(ctx, userID, Played{
		Language:   code,
		Day:        day,
		Score:      result.Score,
		Placements: board.EncodeTilePlacements(placements),
		PlayedAt:   now,
	}, now)
	if err != nil {
		return Attempt{}, err
	}
	a := Attempt{
		Score:   result.Score,
		Words:   game.WordsOf(result),
		NewBest: before == nil || result.Score > before.Score,
		Best:    *toBest(after),
		Awarded: []string{},
	}
	if before == nil {
		// The first move of the day may complete an event.
		awarded, err := s.grant(ctx, userID)
		if err != nil {
			return Attempt{}, err
		}
		a.Awarded = awarded
	}
	return a, nil
}

// grant awards the skins of every completed event and returns the new ones.
func (s *Service) grant(ctx context.Context, userID int64) ([]string, error) {
	played, err := s.repo.Days(ctx, userID)
	if err != nil {
		return nil, err
	}
	infos, err := s.events(ctx, userID, played, s.today())
	if err != nil {
		return nil, err
	}
	awarded := []string{}
	for _, info := range infos {
		if info.JustAwarded {
			awarded = append(awarded, info.Event.Skin)
		}
	}
	return awarded, nil
}

// RewardSkins returns the skins userID earned in events. It is a
// skin.UnlockedFunc. Events completed but not yet rewarded are rewarded
// first, so a skin added to an event later reaches everyone who did it.
func (s *Service) RewardSkins(ctx context.Context, userID int64) ([]string, error) {
	if _, err := s.grant(ctx, userID); err != nil {
		return nil, err
	}
	return s.repo.Rewards(ctx, userID, string(cosmetics.KindSkin))
}

// StreakOf returns the streak of userID.
func (s *Service) StreakOf(ctx context.Context, userID int64) (Streak, error) {
	played, err := s.repo.Days(ctx, userID)
	if err != nil {
		return Streak{}, err
	}
	return ComputeStreak(played, s.today(), s.source.Has), nil
}

// Streaks returns current and longest streak of userID. It is a
// user.StreakFunc.
func (s *Service) Streaks(ctx context.Context, userID int64) (int, int, error) {
	st, err := s.StreakOf(ctx, userID)
	return st.Current, st.Longest, err
}

// Reminder returns the running streak of userID, and whether there is a
// challenge today that they have not played in any language.
func (s *Service) Reminder(ctx context.Context, userID int64) (int, bool, error) {
	st, err := s.StreakOf(ctx, userID)
	if err != nil {
		return 0, false, err
	}
	return st.Current, !st.PlayedToday && s.source.Has(s.today()), nil
}

// Friends ranks the best moves of userID and their friends in a challenge,
// with the words they played. It is revealed the day after, like the
// solution, so nobody can copy the move of a friend.
func (s *Service) Friends(ctx context.Context, userID int64, code string, day time.Time) ([]Ranking, error) {
	_, lang, b, rack, err := s.load(code, day)
	if err != nil {
		return nil, err
	}
	if !day.Before(s.today()) {
		return nil, ErrNotRevealed
	}
	entries, err := s.repo.Leaderboard(ctx, userID, code, day)
	if err != nil {
		return nil, err
	}
	ranking := make([]Ranking, len(entries))
	for i, e := range entries {
		rank := i + 1
		if i > 0 && e.Score.Score == entries[i-1].Score.Score {
			rank = ranking[i-1].Rank
		}
		placements, words := revealMove(lang, b, rack, e.Score)
		ranking[i] = Ranking{
			Rank:       rank,
			User:       e.User,
			Score:      e.Score.Score,
			Placements: placements,
			Words:      words,
			AchievedAt: e.Score.AchievedAt,
			Me:         e.User.ID == userID,
		}
	}
	return ranking, nil
}

// revealMove returns the tiles and the words of a stored move. Both are empty
// when it cannot be read or is not legal in the challenge, its score counts
// anyway.
func revealMove(lang *language.Language, b *board.Board, rack tiles.Rack, sc Score) ([]board.TilePlacement, []string) {
	stored, err := board.DecodeTilePlacements(sc.Placements)
	if err != nil {
		return nil, []string{}
	}
	input := make([]game.PlacementInput, len(stored))
	for i, p := range stored {
		input[i] = game.PlacementInput{
			Row:     p.Coordinate.Row,
			Column:  p.Coordinate.Column,
			Letter:  string(p.Tile.Letter),
			IsJoker: p.Tile.IsJoker,
		}
	}
	placements, result, err := game.Evaluate(lang, b, rack, input)
	if err != nil {
		return nil, []string{}
	}
	words := []string{}
	for _, w := range game.WordsOf(result) {
		words = append(words, w.Word)
	}
	return placements, words
}

// open fails unless day is today: only the challenge of today can be played.
func (s *Service) open(day time.Time) error {
	today := s.today()
	if day.After(today) {
		return ErrNotFound
	}
	if day.Before(today) {
		return ErrClosed
	}
	return nil
}

// load finds a challenge and decodes its position. Challenges of days to
// come are not found, so nobody sees them early.
func (s *Service) load(code string, day time.Time) (*pkgdaily.Challenge, *language.Language, *board.Board, tiles.Rack, error) {
	lang, err := lookupLanguage(code)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if day.After(s.today()) {
		return nil, nil, nil, nil, ErrNotFound
	}
	ch, err := s.source.Get(code, day)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	b, rack, err := ch.Position()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return ch, lang, b, rack, nil
}

func eventDay(day time.Time) *EventDay {
	e, ok := events.On(day)
	if !ok {
		return nil
	}
	return &EventDay{Event: e, Day: e.Day(day)}
}

func languageCodes() []string {
	codes := []string{}
	for _, c := range languages.GetAvailableLanguageCodes() {
		codes = append(codes, string(c))
	}
	slices.Sort(codes)
	return codes
}

func lookupLanguage(code string) (*language.Language, error) {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return nil, meta.ErrLanguageNotFound
	}
	return lang, nil
}

func toBest(sc Score) *Best {
	placements, err := board.DecodeTilePlacements(sc.Placements)
	if err != nil {
		placements = []board.TilePlacement{}
	}
	return &Best{Score: sc.Score, Attempts: sc.Attempts, Placements: placements, AchievedAt: sc.AchievedAt}
}
