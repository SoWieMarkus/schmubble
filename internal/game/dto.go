package game

import (
	"time"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// View is a game as seen by one of its players.
type View struct {
	st *state
	// The viewing player, nil if the viewer does not take part.
	me *player
	// Fills the online flag of human players. Nil leaves it out.
	presence Presence
}

// Requests.

type OpponentBody struct {
	// A friend to invite. Leave empty for a bot.
	UserID int64 `json:"userId,omitempty" binding:"optional" example:"2"`
	// Id of a bot from GET /bots. Leave empty for a friend.
	Bot string `json:"bot,omitempty" binding:"optional" validate:"omitempty,max=64" example:"pip"`
}

// AssistsBody are the assists of a game. They hold for every player.
type AssistsBody struct {
	// Rate the move being built against the best possible move.
	MoveRating bool `json:"moveRating" example:"true"`
	// Tell a player when no word can be placed.
	NoMove bool `json:"noMove" example:"false"`
}

type CreateGameBody struct {
	Language string `json:"language" validate:"required,max=8" example:"de"`
	// Board preset from GET /boards, the default board when empty. It decides
	// the mode of the game.
	Board     string         `json:"board,omitempty" validate:"max=32"                     example:"diamond"`
	Opponents []OpponentBody `json:"opponents"       validate:"required,min=1,max=3,dive"`
	// Help for every player, all off when missing.
	Assists *AssistsBody `json:"assists,omitempty" binding:"optional"`
}

type PlacementBody struct {
	Row    int `json:"row"    validate:"min=0,max=29" example:"7"`
	Column int `json:"column" validate:"min=0,max=29" example:"7"`
	// For a joker the letter it stands for.
	Letter  string `json:"letter"  validate:"required,max=4" example:"A"`
	IsJoker bool   `json:"isJoker" example:"false"`
}

type TileBody struct {
	// Ignored for jokers.
	Letter  string `json:"letter"  validate:"max=4" example:"Q"`
	IsJoker bool   `json:"isJoker" example:"false"`
}

type PreviewBody struct {
	Placements []PlacementBody `json:"placements" validate:"required,max=7,dive"`
}

type MoveBody struct {
	Type string `json:"type" validate:"required,oneof=place exchange pass forfeit" enums:"place,exchange,pass,forfeit"`
	// Tiles to place, for type place.
	Placements []PlacementBody `json:"placements,omitempty" binding:"optional" validate:"max=7,dive"`
	// Tiles to swap, for type exchange.
	Tiles []TileBody `json:"tiles,omitempty" binding:"optional" validate:"max=7,dive"`
}

type EmoteBody struct {
	// One of clown, skull, party, smirk, fire, hourglass, mindblown, muscle, hearteyes.
	Emote string `json:"emote" validate:"required,max=32" enums:"clown,skull,party,smirk,fire,hourglass,mindblown,muscle,hearteyes" example:"fire"`
}

// Responses.

type CreateGameResponse struct {
	ID int64 `json:"id" example:"1"`
}

type TileResponse struct {
	Letter  string `json:"letter"  example:"A"`
	Score   int    `json:"score"   example:"1"`
	IsJoker bool   `json:"isJoker" example:"false"`
}

type BoardTileResponse struct {
	Row    int `json:"row"    example:"7"`
	Column int `json:"column" example:"7"`
	TileResponse
	// Move that placed the tile.
	TurnNumber int `json:"turnNumber" example:"0"`
}

type BoardResponse struct {
	Width  int `json:"width"  example:"15"`
	Height int `json:"height" example:"15"`
	// One string per row, one character per cell: '#' no cell, '.' plain,
	// 'S' start, '1' double letter, '2' triple letter, '3' double word,
	// '4' triple word.
	Layout []string            `json:"layout"`
	Tiles  []BoardTileResponse `json:"tiles"`
}

type PlayerResponse struct {
	ID   int64 `json:"id"   example:"11"`
	Seat int   `json:"seat" example:"0"`
	// The account of a human player. Missing for bots and deleted accounts.
	User *user.SummaryResponse `json:"user,omitempty" binding:"optional"`
	// The level of a bot. Missing for humans.
	Bot BotLevel `json:"bot,omitempty" binding:"optional" enums:"easy,medium,hard,expert"`
	// The persona of a bot, see GET /bots. Missing for humans and for bots
	// of older games.
	BotID string `json:"botId,omitempty" binding:"optional" example:"pip"`
	// Display name of the bot persona in the language of the game.
	BotName string `json:"botName,omitempty" binding:"optional" example:"Pip"`
	// Skin on the back of the player's tiles: the user's choice or the skin
	// of the bot persona. "default" for older bots and deleted accounts.
	Skin            string `json:"skin" example:"default"`
	InviteStatus    string `json:"inviteStatus" enums:"pending,accepted,declined"`
	Active          bool   `json:"active"`
	Score           int    `json:"score" example:"42"`
	FinalAdjustment int    `json:"finalAdjustment" example:"-3"`
	RackCount       int    `json:"rackCount" example:"7"`
	Won             bool   `json:"won"`
	// XP the player earned with the completed game. Missing for bots and
	// before the game is completed.
	XPEarned *int `json:"xpEarned,omitempty" binding:"optional" example:"30"`
	// Whether the human player is connected right now. Missing for bots and
	// deleted accounts.
	Online *bool `json:"online,omitempty" binding:"optional" example:"true"`
}

type MoveResponse struct {
	TurnNumber int       `json:"turnNumber" example:"3"`
	PlayerID   int64     `json:"playerId"   example:"11"`
	Type       string    `json:"type"       enums:"place,exchange,pass,forfeit"`
	Score      int       `json:"score"      example:"18"`
	Words      []Word    `json:"words"`
	CreatedAt  time.Time `json:"createdAt"`
	// Tiles placed, for type place.
	Placements []BoardTileResponse `json:"placements"`
	// Number of tiles swapped, for type exchange. Which tiles stays secret.
	ExchangedCount int `json:"exchangedCount" example:"0"`
	// The server forfeited the turn because the player did not move for
	// too long, for type forfeit.
	TimedOut bool `json:"timedOut"`
	// Whether GET /games/{gameID}/moves/{turn}/analysis works for the move:
	// the game is over and the rack of the move was recorded.
	Analyzable bool `json:"analyzable"`
}

// MoveAnalysisResponse compares a move with what was possible.
type MoveAnalysisResponse struct {
	// The rack of the player before the move.
	Rack []TileResponse `json:"rack"`
	// The placement with the most points. Missing when no word could be placed.
	Best *BestMoveResponse `json:"best,omitempty" binding:"optional"`
}

type BestMoveResponse struct {
	Score int    `json:"score" example:"42"`
	Words []Word `json:"words"`
	// Tiles to place, with the turn of the analyzed move.
	Placements []BoardTileResponse `json:"placements"`
}

type GameResponse struct {
	ID       int64  `json:"id"       example:"1"`
	Language string `json:"language" example:"de"`
	// Content id of the dictionary the game is played with, see
	// GET /content/manifest. Apps check moves locally with it.
	DictionaryID string `json:"dictionaryId" example:"088a1b860e19eeb2"`
	State        string `json:"state"    enums:"waiting_for_players,in_progress,abandoned,completed"`
	// Changes with every update. Compare it with websocket events.
	Version       int64      `json:"version" example:"4"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	StartedAt     *time.Time `json:"startedAt,omitempty"     binding:"optional"`
	TurnStartedAt *time.Time `json:"turnStartedAt,omitempty" binding:"optional"`
	FinishedAt    *time.Time `json:"finishedAt,omitempty"    binding:"optional"`
	// When the game is forfeited for the human on turn unless they move.
	// Missing when a bot or nobody is on turn.
	ForfeitAt *time.Time       `json:"forfeitAt,omitempty" binding:"optional"`
	Players   []PlayerResponse `json:"players"`
	// Player on turn while the game is in progress.
	CurrentPlayerID *int64 `json:"currentPlayerId,omitempty" binding:"optional"`
	MyPlayerID      int64  `json:"myPlayerId" example:"11"`
	// Player id of the creator.
	CreatorPlayerID *int64      `json:"creatorPlayerId,omitempty" binding:"optional"`
	Assists         AssistsBody `json:"assists"`
	// How long the game takes: size of the board and the bag, and XP.
	Mode     string         `json:"mode" enums:"classic,blitz,marathon"`
	Board    BoardResponse  `json:"board"`
	Rack     []TileResponse `json:"rack"`
	BagCount int            `json:"bagCount" example:"64"`
	LastMove *MoveResponse  `json:"lastMove,omitempty" binding:"optional"`
}

// AssistResponse is the help for the player on turn, see GET
// /games/{gameID}/assist. Only the fields of the assists the game has are set.
type AssistResponse struct {
	// Whether any word can be placed, for the noMove assist. Exchanging or
	// passing is possible either way.
	HasMove *bool `json:"hasMove,omitempty" binding:"optional" example:"true"`
	// Score of the best possible move, for the moveRating assist.
	BestScore *int `json:"bestScore,omitempty" binding:"optional" example:"42"`
}

type GameSummaryResponse struct {
	ID            int64      `json:"id"       example:"1"`
	Language      string     `json:"language" example:"de"`
	State         string     `json:"state"    enums:"waiting_for_players,in_progress,abandoned,completed"`
	Version       int64      `json:"version"  example:"4"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	TurnStartedAt *time.Time `json:"turnStartedAt,omitempty" binding:"optional"`
	// When the game is forfeited for the human on turn unless they move.
	// Missing when a bot or nobody is on turn.
	ForfeitAt       *time.Time       `json:"forfeitAt,omitempty" binding:"optional"`
	Players         []PlayerResponse `json:"players"`
	CurrentPlayerID *int64           `json:"currentPlayerId,omitempty" binding:"optional"`
	CreatorPlayerID *int64           `json:"creatorPlayerId,omitempty" binding:"optional"`
	MyPlayerID      int64            `json:"myPlayerId" example:"11"`
	Assists         AssistsBody      `json:"assists"`
	// How long the game takes: size of the board and the bag, and XP.
	Mode string `json:"mode" enums:"classic,blitz,marathon"`
}

type MoveErrorResponse struct {
	Code string `json:"code" example:"invalid_word"`
	// The word that does not exist, for code invalid_word.
	Word string `json:"word,omitempty" binding:"optional" example:"XYZ"`
}

type PreviewResponse struct {
	Valid bool   `json:"valid"`
	Score int    `json:"score" example:"23"`
	Words []Word `json:"words"`
	// Why the placement is not allowed, when valid is false.
	Error *MoveErrorResponse `json:"error,omitempty" binding:"optional"`
}

// Conversions.

func toTileResponse(t tiles.Tile) TileResponse {
	return TileResponse{Letter: string(t.Letter), Score: t.Score, IsJoker: t.IsJoker}
}

// toPlayerResponse describes a player of a game in the given language; bots
// show their persona for that language.
func toPlayerResponse(p *player, lang string) PlayerResponse {
	r := PlayerResponse{
		ID:              p.row.ID,
		Seat:            int(p.row.Seat),
		Bot:             p.botLevel(),
		InviteStatus:    p.row.InviteStatus,
		Active:          p.active(),
		Score:           int(p.row.Score),
		FinalAdjustment: int(p.row.FinalAdjustment),
		RackCount:       len(p.rack),
		Won:             p.row.Won == 1,
		Skin:            cosmetics.DefaultSkin,
	}
	if p.row.XpEarned != nil {
		xp := int(*p.row.XpEarned)
		r.XPEarned = &xp
	}
	if p.user != nil {
		s := user.ToSummary(*p.user)
		r.User = &s
		r.Skin = s.Skin
	}
	if p.row.BotID != nil {
		if b, ok := bots.Get(*p.row.BotID); ok {
			b = b.For(lang)
			r.BotID, r.BotName, r.Skin = b.ID, b.Name, b.TileSkin()
		}
	}
	return r
}

func toBoardTiles(placements []board.TilePlacement, turn int) []BoardTileResponse {
	r := make([]BoardTileResponse, len(placements))
	for i, p := range placements {
		r[i] = BoardTileResponse{
			Row: p.Coordinate.Row, Column: p.Coordinate.Column,
			TileResponse: toTileResponse(p.Tile), TurnNumber: turn,
		}
	}
	return r
}

func toMoveAnalysisResponse(a *MoveAnalysis, turn int) MoveAnalysisResponse {
	r := MoveAnalysisResponse{Rack: make([]TileResponse, len(a.Rack))}
	for i, t := range a.Rack {
		r.Rack[i] = toTileResponse(t)
	}
	if a.Best != nil {
		r.Best = &BestMoveResponse{Score: a.Best.Score, Words: a.Best.Words, Placements: toBoardTiles(a.Best.Placements, turn)}
	}
	return r
}

func toMoveResponse(m *move) MoveResponse {
	r := MoveResponse{
		TurnNumber: int(m.row.TurnNumber),
		PlayerID:   m.row.GamePlayerID,
		Type:       m.row.Type,
		Score:      int(m.row.Score),
		Words:      m.words,
		CreatedAt:  m.row.CreatedAt,
		Placements: []BoardTileResponse{},
		TimedOut:   m.timedOut(),
	}
	if r.Words == nil {
		r.Words = []Word{}
	}
	switch match.MoveType(m.row.Type) {
	case match.MoveTypePlace:
		placements, _ := board.DecodeTilePlacements(m.row.Payload)
		r.Placements = toBoardTiles(placements, r.TurnNumber)
	case match.MoveTypeExchange:
		exchanged, _ := tiles.DecodeTiles(m.row.Payload)
		r.ExchangedCount = len(exchanged)
	}
	return r
}

func (v *View) players() []PlayerResponse {
	players := make([]PlayerResponse, len(v.st.players))
	for i, p := range v.st.players {
		players[i] = toPlayerResponse(p, v.st.game.Language)
		if u := players[i].User; u != nil && v.presence != nil {
			online := v.presence.IsOnline(u.ID)
			players[i].Online = &online
		}
	}
	return players
}

func (v *View) currentPlayerID() *int64 {
	if cur := v.st.current(); cur != nil {
		return &cur.row.ID
	}
	return nil
}

func (v *View) creatorPlayerID() *int64 {
	if v.st.game.CreatedBy == nil {
		return nil
	}
	if p := v.st.playerByUser(*v.st.game.CreatedBy); p != nil {
		return &p.row.ID
	}
	return nil
}

func (v *View) myPlayerID() int64 {
	if v.me == nil {
		return 0
	}
	return v.me.row.ID
}

// Summary is the compact form for game lists.
func (v *View) Summary() GameSummaryResponse {
	g := v.st.game
	return GameSummaryResponse{
		ID:              g.ID,
		Language:        g.Language,
		State:           g.State,
		Version:         g.Version,
		CreatedAt:       g.CreatedAt,
		UpdatedAt:       g.UpdatedAt,
		TurnStartedAt:   g.TurnStartedAt,
		ForfeitAt:       v.st.forfeitAt(),
		Players:         v.players(),
		CurrentPlayerID: v.currentPlayerID(),
		CreatorPlayerID: v.creatorPlayerID(),
		MyPlayerID:      v.myPlayerID(),
		Assists:         AssistsBody(v.st.assists()),
		Mode:            string(v.st.mode()),
	}
}

// Response is the full state for the game page.
func (v *View) Response() GameResponse {
	g := v.st.game
	layout := v.st.layout()
	r := GameResponse{
		ID:              g.ID,
		Language:        g.Language,
		DictionaryID:    v.st.lang.DictionaryID,
		State:           g.State,
		Version:         g.Version,
		CreatedAt:       g.CreatedAt,
		UpdatedAt:       g.UpdatedAt,
		StartedAt:       g.StartedAt,
		TurnStartedAt:   g.TurnStartedAt,
		FinishedAt:      g.FinishedAt,
		ForfeitAt:       v.st.forfeitAt(),
		Players:         v.players(),
		CurrentPlayerID: v.currentPlayerID(),
		CreatorPlayerID: v.creatorPlayerID(),
		MyPlayerID:      v.myPlayerID(),
		Assists:         AssistsBody(v.st.assists()),
		Mode:            string(v.st.mode()),
		Board: BoardResponse{
			Width:  layout.Width(),
			Height: layout.Height(),
			Layout: splitLines(layout.Encode()),
			Tiles:  []BoardTileResponse{},
		},
		Rack:     []TileResponse{},
		BagCount: len(v.st.bag),
	}
	for _, m := range v.st.moves {
		if m.row.Type == string(match.MoveTypePlace) {
			r.Board.Tiles = append(r.Board.Tiles, toMoveResponse(m).Placements...)
		}
	}
	if v.me != nil {
		for _, t := range v.me.rack {
			r.Rack = append(r.Rack, toTileResponse(t))
		}
	}
	if n := len(v.st.moves); n > 0 {
		last := v.move(v.st.moves[n-1])
		r.LastMove = &last
	}
	return r
}

// Moves returns the history of the game, oldest first.
func (v *View) Moves() []MoveResponse {
	moves := make([]MoveResponse, len(v.st.moves))
	for i, m := range v.st.moves {
		moves[i] = v.move(m)
	}
	return moves
}

func (v *View) move(m *move) MoveResponse {
	r := toMoveResponse(m)
	r.Analyzable = v.st.analyzable(m)
	return r
}

func splitLines(s string) []string {
	lines := []string{}
	start := 0
	for i := range len(s) {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	return append(lines, s[start:])
}
