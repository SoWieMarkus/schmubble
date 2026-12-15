package daily

import (
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/events"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/level"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

type BestResponse struct {
	Score    int `json:"score"    example:"31"`
	Attempts int `json:"attempts" example:"3"`
	// The move that reached the score.
	Placements []level.LevelTileResponse `json:"placements"`
	AchievedAt time.Time                 `json:"achievedAt"`
}

type EventNameResponse struct {
	En string `json:"en" example:"Advent"`
	De string `json:"de" example:"Advent"`
}

type EventDayResponse struct {
	ID string `json:"id" example:"advent-2026"`
	// The name by language, the challenge is titled "<name> #<day>".
	Name EventNameResponse `json:"name"`
	// 1 for the first day of the event.
	Day int `json:"day" example:"1"`
	// Number of days of the event.
	Days int `json:"days" example:"24"`
}

type StreakResponse struct {
	// Days played in a row. A missed day is forgiven when no other missed
	// day was forgiven in the 6 days before it.
	Current int `json:"current" example:"12"`
	Longest int `json:"longest" example:"30"`
	// Whether a challenge was played today.
	PlayedToday bool `json:"playedToday"`
	// Whether a day missed now would be forgiven.
	FreezeAvailable bool `json:"freezeAvailable"`
	// The last 7 days, oldest first, ending today.
	Days []StreakDayResponse `json:"days"`
}

type StreakDayResponse struct {
	// UTC day as YYYY-MM-DD.
	Date string `json:"date" example:"2026-12-02"`
	// played; frozen: missed but forgiven; missed: the streak broke; none:
	// no challenge or before the first played day; open: today, not played yet.
	State string `json:"state" enums:"played,frozen,missed,none,open"`
	// Name of the icon of the event of the day, shown instead of the flame
	// when played. Missing outside events. Kept for older apps, draw
	// iconPaths instead.
	Icon string `json:"icon,omitempty" binding:"optional" example:"santa-hat"`
	// SVG paths of the icon on a 24 px grid, stroked 2 px wide with round
	// ends like the lucide icons. Missing outside events.
	IconPaths []string `json:"iconPaths,omitempty" binding:"optional"`
}

type CardResponse struct {
	Language string `json:"language" example:"de"`
	// UTC day as YYYY-MM-DD.
	Date string `json:"date" example:"2026-12-01"`
	// Whether there is a challenge on this day.
	Available bool              `json:"available"`
	Event     *EventDayResponse `json:"event,omitempty" binding:"optional"`
	// The player's best move. Missing when not played.
	Best *BestResponse `json:"best,omitempty" binding:"optional"`
	// Score of the best possible move, only once the day is over.
	SolutionScore int `json:"solutionScore,omitempty" binding:"optional" example:"64"`
	// XP the day paid with this challenge once it was over: up to 50 for the
	// best possible move, for the language with the best result only.
	XPEarned int `json:"xpEarned,omitempty" binding:"optional" example:"38"`
}

type EventResponse struct {
	ID   string            `json:"id" example:"advent-2026"`
	Name EventNameResponse `json:"name"`
	From string            `json:"from" example:"2026-12-01"`
	To   string            `json:"to"   example:"2026-12-24"`
	// Skin earned by completing the event, empty when there is none.
	Skin string `json:"skin" example:"advent"`
	// Name of the icon of the event, missing for the default one. Kept for
	// older apps, draw iconPaths instead.
	Icon string `json:"icon,omitempty" binding:"optional" example:"santa-hat"`
	// SVG paths of the icon on a 24 px grid, stroked 2 px wide with round
	// ends like the lucide icons. Missing for the default one.
	IconPaths []string `json:"iconPaths,omitempty" binding:"optional"`
	Status    string   `json:"status" enums:"upcoming,active,completed,failed"`
	// Days played so far.
	Played int `json:"played" example:"5"`
	Total  int `json:"total"  example:"24"`
	// Forgiven missed days so far.
	Missed int `json:"missed" example:"1"`
	// Whether the player owns the skin.
	Awarded bool `json:"awarded"`
	// Whether the skin was awarded just now.
	JustAwarded bool `json:"justAwarded"`
}

type OverviewResponse struct {
	// Today as YYYY-MM-DD, UTC.
	Today string `json:"today" example:"2026-12-01"`
	// When the next challenges start.
	NextAt     time.Time       `json:"nextAt"`
	Challenges []CardResponse  `json:"challenges"`
	Yesterday  []CardResponse  `json:"yesterday"`
	Streak     StreakResponse  `json:"streak"`
	Events     []EventResponse `json:"events"`
}

type CalendarResponse struct {
	// The month as YYYY-MM.
	Month string `json:"month" example:"2026-12"`
	// Day of the earliest challenge as YYYY-MM-DD, there is nothing before it.
	First string `json:"first" example:"2026-12-01"`
	// The challenges of the month up to today, by day and language. Days
	// without a challenge are missing.
	Days []CardResponse `json:"days"`
}

type SolutionResponse struct {
	Score      int                       `json:"score" example:"64"`
	Placements []level.LevelTileResponse `json:"placements"`
	Words      []string                  `json:"words"`
}

type ResultResponse struct {
	// 1 for the best score, equal scores share a rank.
	Rank int `json:"rank" example:"3"`
	// Percent of the other players with a lower best score.
	BetterThan int `json:"betterThan" example:"87"`
	// Percent of all players who found the best possible move, 1 to 100.
	// Missing unless the player found it and is not the only player.
	FoundBest *int `json:"foundBest,omitempty" binding:"optional" example:"12"`
}

type ChallengeResponse struct {
	Language string            `json:"language" example:"de"`
	Date     string            `json:"date"     example:"2026-12-01"`
	Event    *EventDayResponse `json:"event,omitempty" binding:"optional"`
	// Board preset the layout comes from.
	Board level.LevelBoardResponse `json:"board"`
	Rack  []game.TileResponse      `json:"rack"`
	// The player's best move. Missing when not played.
	Best *BestResponse `json:"best,omitempty" binding:"optional"`
	// Whether the day is over and the results are revealed.
	Revealed bool `json:"revealed"`
	// Best possible move, once revealed.
	Solution *SolutionResponse `json:"solution,omitempty" binding:"optional"`
	// Players of the challenge, once revealed.
	Players int `json:"players" example:"120"`
	// How the player did, once revealed and when played.
	Result *ResultResponse `json:"result,omitempty" binding:"optional"`
}

type AttemptResponse struct {
	Score int         `json:"score" example:"27"`
	Words []game.Word `json:"words"`
	// Whether the move beat the previous best.
	NewBest bool         `json:"newBest"`
	Best    BestResponse `json:"best"`
	// Skins awarded because the move completed an event.
	Awarded []string `json:"awarded"`
}

type RankingResponse struct {
	Rank  int                  `json:"rank"  example:"1"`
	User  user.SummaryResponse `json:"user"`
	Score int                  `json:"score" example:"31"`
	// The move that reached the score.
	Placements []level.LevelTileResponse `json:"placements"`
	// The words of the move, main word first.
	Words      []string  `json:"words" example:"REGIEN"`
	AchievedAt time.Time `json:"achievedAt"`
	Me         bool      `json:"me"`
}

// Conversions.

func toTiles(placements []board.TilePlacement) []level.LevelTileResponse {
	out := make([]level.LevelTileResponse, len(placements))
	for i, p := range placements {
		out[i] = level.LevelTileResponse{
			Row:          p.Coordinate.Row,
			Column:       p.Coordinate.Column,
			TileResponse: game.TileResponse{Letter: string(p.Tile.Letter), Score: p.Tile.Score, IsJoker: p.Tile.IsJoker},
		}
	}
	return out
}

func toRack(rack tiles.Rack) []game.TileResponse {
	out := make([]game.TileResponse, len(rack))
	for i, t := range rack {
		out[i] = game.TileResponse{Letter: string(t.Letter), Score: t.Score, IsJoker: t.IsJoker}
	}
	return out
}

func toBestResponse(b *Best) *BestResponse {
	if b == nil {
		return nil
	}
	return &BestResponse{Score: b.Score, Attempts: b.Attempts, Placements: toTiles(b.Placements), AchievedAt: b.AchievedAt}
}

func toEventName(name map[string]string) EventNameResponse {
	en := name["en"]
	de := name["de"]
	if de == "" {
		de = en
	}
	return EventNameResponse{En: en, De: de}
}

func toEventDayResponse(e *EventDay) *EventDayResponse {
	if e == nil {
		return nil
	}
	return &EventDayResponse{ID: e.Event.ID, Name: toEventName(e.Event.Name), Day: e.Day, Days: e.Event.Days()}
}

func toStreakResponse(s Streak) StreakResponse {
	r := StreakResponse{
		Current:         s.Current,
		Longest:         s.Longest,
		PlayedToday:     s.PlayedToday,
		FreezeAvailable: s.FreezeAvailable,
		Days:            make([]StreakDayResponse, len(s.Days)),
	}
	for i, d := range s.Days {
		r.Days[i] = StreakDayResponse{
			Date:      pkgdaily.FormatDate(d.Date),
			State:     string(d.State),
			Icon:      d.Icon,
			IconPaths: events.IconPaths(d.Icon),
		}
	}
	return r
}

func toCardResponse(c Card) CardResponse {
	return CardResponse{
		Language:      c.Language,
		Date:          pkgdaily.FormatDate(c.Day),
		Available:     c.Available,
		Event:         toEventDayResponse(c.Event),
		Best:          toBestResponse(c.Best),
		SolutionScore: c.SolutionScore,
		XPEarned:      c.XPEarned,
	}
}

func toOverviewResponse(o Overview) OverviewResponse {
	r := OverviewResponse{
		Today:      pkgdaily.FormatDate(o.Today),
		NextAt:     o.NextAt,
		Challenges: make([]CardResponse, len(o.Challenges)),
		Yesterday:  make([]CardResponse, len(o.Yesterday)),
		Streak:     toStreakResponse(o.Streak),
		Events:     make([]EventResponse, len(o.Events)),
	}
	for i, c := range o.Challenges {
		r.Challenges[i] = toCardResponse(c)
	}
	for i, c := range o.Yesterday {
		r.Yesterday[i] = toCardResponse(c)
	}
	for i, e := range o.Events {
		r.Events[i] = EventResponse{
			ID:          e.Event.ID,
			Name:        toEventName(e.Event.Name),
			From:        pkgdaily.FormatDate(e.Event.From),
			To:          pkgdaily.FormatDate(e.Event.To),
			Skin:        e.Event.Skin,
			Icon:        e.Event.Icon,
			IconPaths:   events.IconPaths(e.Event.Icon),
			Status:      string(e.Status),
			Played:      e.Played,
			Total:       e.Total,
			Missed:      e.Missed,
			Awarded:     e.Awarded,
			JustAwarded: e.JustAwarded,
		}
	}
	return r
}

func toCalendarResponse(c Calendar) CalendarResponse {
	r := CalendarResponse{
		Month: c.Month.Format(monthLayout),
		First: pkgdaily.FormatDate(c.First),
		Days:  make([]CardResponse, len(c.Days)),
	}
	for i, card := range c.Days {
		r.Days[i] = toCardResponse(card)
	}
	return r
}

func toChallengeResponse(d *Detail) ChallengeResponse {
	r := ChallengeResponse{
		Language: d.Language,
		Date:     pkgdaily.FormatDate(d.Day),
		Event:    toEventDayResponse(d.Event),
		Board: level.LevelBoardResponse{
			Width:  d.Board.Width(),
			Height: d.Board.Height(),
			Layout: strings.Split(d.Board.Encode(), "\n"),
			Tiles:  toTiles(d.Board.GetState()),
		},
		Rack:     toRack(d.Rack),
		Best:     toBestResponse(d.Best),
		Revealed: d.Revealed,
		Players:  d.Players,
	}
	if d.Solution != nil {
		r.Solution = &SolutionResponse{Score: d.Solution.Score, Placements: toTiles(d.Solution.Placements), Words: d.Solution.Words}
	}
	if d.Result != nil {
		r.Result = &ResultResponse{Rank: d.Result.Rank, BetterThan: d.Result.BetterThan, FoundBest: d.Result.FoundBest}
	}
	return r
}

func toAttemptResponse(a Attempt) AttemptResponse {
	return AttemptResponse{Score: a.Score, Words: a.Words, NewBest: a.NewBest, Best: *toBestResponse(&a.Best), Awarded: a.Awarded}
}

func toRankingResponse(r Ranking) RankingResponse {
	return RankingResponse{
		Rank:       r.Rank,
		User:       user.ToSummary(r.User),
		Score:      r.Score,
		Placements: toTiles(r.Placements),
		Words:      r.Words,
		AchievedAt: r.AchievedAt,
		Me:         r.Me,
	}
}
