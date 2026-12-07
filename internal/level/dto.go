package level

import (
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
)

// Requests.

type SyncAttemptBody struct {
	// Chosen by the client, unique per attempt. An attempt sent twice is
	// counted once.
	ID       string `json:"id"       validate:"required,max=64" example:"0193a1f0-7c4e-7d2a-9f3b-1c2d3e4f5a6b"`
	Language string `json:"language" validate:"required,max=8"  example:"de"`
	Level    int    `json:"level"    validate:"min=1"           example:"1"`
	// Content id of the position the client played (positionId of the level).
	PositionID string `json:"positionId" validate:"required,max=64" example:"801785a48b15fb97"`
	// Content id of the dictionary the client checked the move with.
	DictionaryID string               `json:"dictionaryId" validate:"required,max=64" example:"088a1b860e19eeb2"`
	Placements   []game.PlacementBody `json:"placements"   validate:"required,max=7,dive"`
	// When the move was made, by the clock of the device.
	PlayedAt time.Time `json:"playedAt" validate:"required"`
}

type SyncBody struct {
	Attempts []SyncAttemptBody `json:"attempts" validate:"required,max=100,dive"`
}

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
	// Content id of the position the move was played on (positionId of the
	// level). A best of another position than the level's current one
	// belongs to a replaced position and is not valid anymore.
	PositionID string `json:"positionId" example:"801785a48b15fb97"`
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
	// XP paid out because the best move reached a better medal than ever
	// before in this level: the XP of the new medal minus the XP paid before.
	XPEarned int `json:"xpEarned" example:"40"`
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

type SyncResultResponse struct {
	// The id the client gave the attempt.
	ID     string `json:"id"`
	Status string `json:"status" enums:"accepted,duplicate,rejected"`
	// Why the attempt was rejected: a placement code or one of
	// language_not_found, level_not_found, position_changed,
	// dictionary_unknown, dictionary_expired, invalid_played_at.
	Code string `json:"code,omitempty" binding:"optional" example:"dictionary_expired"`
	// The word that made the move invalid, for invalid_word.
	Word string `json:"word,omitempty" binding:"optional"`
	// Score and medal of the move as computed by the server.
	Score int    `json:"score" example:"27"`
	Medal string `json:"medal" enums:"none,bronze,silver,gold,champion"`
	// The best move of the player in the level after the attempt.
	Best *BestResponse `json:"best,omitempty" binding:"optional"`
	// XP paid out because the best move reached a better medal.
	XPEarned int `json:"xpEarned" example:"20"`
}

type ScoreChangeResponse struct {
	Language  string       `json:"language" example:"de"`
	Level     int          `json:"level"    example:"1"`
	Best      BestResponse `json:"best"`
	ChangedAt time.Time    `json:"changedAt"`
}

type ScoreChangesResponse struct {
	Items []ScoreChangeResponse `json:"items"`
	// Pass as since of the next request. Equals since when nothing changed.
	Cursor time.Time `json:"cursor"`
	// Whether more changes are waiting, request again with cursor.
	More bool `json:"more"`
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
		PositionID: b.PositionID,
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
		Score:    a.Score,
		Medal:    string(a.Medal),
		Words:    a.Words,
		NewBest:  a.NewBest,
		Best:     toBestResponse(a.Best),
		XPEarned: a.XPEarned,
	}
}

func toSyncResultResponse(r SyncResult) SyncResultResponse {
	resp := SyncResultResponse{
		ID:       r.ID,
		Status:   string(r.Status),
		Code:     r.Code,
		Word:     r.Word,
		Score:    r.Score,
		Medal:    r.Medal,
		XPEarned: r.XPEarned,
	}
	if resp.Medal == "" {
		resp.Medal = string(pkglevel.MedalNone)
	}
	if r.Best != nil {
		best := toBestResponse(*r.Best)
		resp.Best = &best
	}
	return resp
}

func toScoreChangesResponse(page ScoreChanges) ScoreChangesResponse {
	resp := ScoreChangesResponse{Items: make([]ScoreChangeResponse, len(page.Changes)), Cursor: page.Cursor, More: page.More}
	for i, c := range page.Changes {
		resp.Items[i] = ScoreChangeResponse{Language: c.Language, Level: c.Level, Best: toBestResponse(c.Best), ChangedAt: c.ChangedAt}
	}
	return resp
}
