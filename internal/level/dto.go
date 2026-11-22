package level

import (
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
)

// Responses.

type ThresholdsResponse struct {
	Bronze int `json:"bronze" example:"8"`
	Silver int `json:"silver" example:"14"`
	Gold   int `json:"gold"   example:"22"`
	// Score of the best possible move.
	Champion int `json:"champion" example:"44"`
}

type LevelTileResponse struct {
	Row    int `json:"row"    example:"7"`
	Column int `json:"column" example:"7"`
	game.TileResponse
}

type LevelBoardResponse struct {
	Width  int `json:"width"  example:"15"`
	Height int `json:"height" example:"15"`
	// One string per row, one character per cell, as in BoardResponse.
	Layout []string            `json:"layout"`
	Tiles  []LevelTileResponse `json:"tiles"`
}

type BestResponse struct {
	Score    int    `json:"score"    example:"31"`
	Medal    string `json:"medal"    enums:"none,bronze,silver,gold,champion"`
	Attempts int    `json:"attempts" example:"3"`
	// The move that reached the score.
	Placements []LevelTileResponse `json:"placements"`
	AchievedAt time.Time           `json:"achievedAt"`
}

type LevelSummaryResponse struct {
	Number   int    `json:"number"   example:"1"`
	Language string `json:"language" example:"de"`
	// Board preset the layout comes from.
	Preset     string             `json:"preset" example:"default"`
	Thresholds ThresholdsResponse `json:"thresholds"`
	// Number of different legal moves.
	Moves int `json:"moves" example:"203"`
	// Medal of the best move, "none" when not played or below bronze.
	Medal string `json:"medal" enums:"none,bronze,silver,gold,champion"`
	// The player's best move. Missing when the level was not played yet.
	Best *BestResponse `json:"best,omitempty" binding:"optional"`
}

type LevelResponse struct {
	LevelSummaryResponse
	Board LevelBoardResponse  `json:"board"`
	Rack  []game.TileResponse `json:"rack"`
}

type AttemptResponse struct {
	Score int         `json:"score" example:"27"`
	Medal string      `json:"medal" enums:"none,bronze,silver,gold,champion"`
	Words []game.Word `json:"words"`
	// Whether the move beat the previous best.
	NewBest bool         `json:"newBest"`
	Best    BestResponse `json:"best"`
}

type RankingResponse struct {
	// 1 for the best score. Equal scores share a rank.
	Rank       int                  `json:"rank"  example:"1"`
	User       user.SummaryResponse `json:"user"`
	Score      int                  `json:"score" example:"31"`
	Medal      string               `json:"medal" enums:"none,bronze,silver,gold,champion"`
	AchievedAt time.Time            `json:"achievedAt"`
	// Whether this row is the logged in user.
	Me bool `json:"me"`
}

// Conversions.

func toRankingResponse(r Ranking) RankingResponse {
	return RankingResponse{
		Rank:       r.Rank,
		User:       user.ToSummary(r.User),
		Score:      r.Score,
		Medal:      string(r.Medal),
		AchievedAt: r.AchievedAt,
		Me:         r.Me,
	}
}

func toTiles(placements []board.TilePlacement) []LevelTileResponse {
	out := make([]LevelTileResponse, len(placements))
	for i, p := range placements {
		out[i] = LevelTileResponse{
			Row:          p.Coordinate.Row,
			Column:       p.Coordinate.Column,
			TileResponse: game.TileResponse{Letter: string(p.Tile.Letter), Score: p.Tile.Score, IsJoker: p.Tile.IsJoker},
		}
	}
	return out
}

func toBestResponse(b Best) BestResponse {
	return BestResponse{
		Score:      b.Score,
		Medal:      string(b.Medal),
		Attempts:   b.Attempts,
		Placements: toTiles(b.Placements),
		AchievedAt: b.AchievedAt,
	}
}

func toSummaryResponse(code string, s Summary) LevelSummaryResponse {
	t := s.Level.Thresholds
	r := LevelSummaryResponse{
		Number:     s.Level.Number,
		Language:   code,
		Preset:     s.Level.Preset,
		Thresholds: ThresholdsResponse{Bronze: t.Bronze, Silver: t.Silver, Gold: t.Gold, Champion: t.Champion},
		Moves:      s.Level.Moves,
		Medal:      string(pkglevel.MedalNone),
	}
	if s.Best != nil {
		best := toBestResponse(*s.Best)
		r.Best = &best
		r.Medal = best.Medal
	}
	return r
}

func toLevelResponse(code string, d *Detail) LevelResponse {
	rack := make([]game.TileResponse, len(d.Rack))
	for i, t := range d.Rack {
		rack[i] = game.TileResponse{Letter: string(t.Letter), Score: t.Score, IsJoker: t.IsJoker}
	}
	return LevelResponse{
		LevelSummaryResponse: toSummaryResponse(code, d.Summary),
		Board: LevelBoardResponse{
			Width:  d.Board.Width(),
			Height: d.Board.Height(),
			Layout: strings.Split(d.Board.Encode(), "\n"),
			Tiles:  toTiles(d.Board.GetState()),
		},
		Rack: rack,
	}
}

func toAttemptResponse(a Attempt) AttemptResponse {
	return AttemptResponse{
		Score:   a.Score,
		Medal:   string(a.Medal),
		Words:   a.Words,
		NewBest: a.NewBest,
		Best:    toBestResponse(a.Best),
	}
}
