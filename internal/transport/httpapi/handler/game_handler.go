package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/schmubble/internal/domain/game"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpx"
	appmw "github.com/SoWieMarkus/schmubble/internal/transport/middleware"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
)

// GameHandler exposes the game lifecycle and move endpoints. All routes are
// mounted behind the Authenticator middleware.
type GameHandler struct {
	games       *game.Service
	moveLimiter func(http.Handler) http.Handler
}

func NewGameHandler(games *game.Service, moveLimiter func(http.Handler) http.Handler) *GameHandler {
	return &GameHandler{games: games, moveLimiter: moveLimiter}
}

// Routes returns the game sub-router (mounted at /games). The caller is
// responsible for applying the Authenticator middleware.
func (h *GameHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/", h.create)
	r.Get("/", h.listMine)
	r.Route("/{gameID}", func(gr chi.Router) {
		gr.Get("/", h.get)
		gr.Post("/join", h.join)
		gr.Post("/bots", h.addBot)
		gr.Post("/ready", h.ready)
		// Move submissions carry the per-user rate limiter so that reads and
		// other lifecycle calls are not throttled by the move budget.
		gr.With(h.moveLimiter).Post("/moves", h.applyMove)
		gr.Post("/validate", h.validate)
	})
	return r
}

// ---- DTOs ----

type createGameRequest struct {
	Language string `json:"language" validate:"required,min=2,max=8"`
	Board    string `json:"board" validate:"max=32"`
}

type playerDTO struct {
	ID        int64  `json:"id"`
	UserID    *int64 `json:"userId,omitempty"`
	IsBot     bool   `json:"isBot"`
	Ready     bool   `json:"ready"`
	Active    bool   `json:"active"`
	TurnOrder int32  `json:"turnOrder"`
	Score     int32  `json:"score"`
}

type moveDTO struct {
	ID         int64  `json:"id"`
	PlayerID   int64  `json:"playerId"`
	TurnNumber int32  `json:"turnNumber"`
	Type       string `json:"type"`
	Payload    string `json:"payload"`
}

type gameDTO struct {
	ID                 int64       `json:"id"`
	State              string      `json:"state"`
	Language           string      `json:"language"`
	Board              string      `json:"board"`
	CurrentPlayerIndex int32       `json:"currentPlayerIndex"`
	Players            []playerDTO `json:"players"`
	Moves              []moveDTO   `json:"moves"`
}

type applyMoveRequest struct {
	Type    string `json:"type" validate:"required,oneof=place exchange pass forfeit"`
	Payload string `json:"payload"`
}

type applyMoveResponse struct {
	Game         gameDTO `json:"game"`
	NextPlayerID int64   `json:"nextPlayerId"`
	Finished     bool    `json:"finished"`
}

type validateRequest struct {
	Placements []board.TilePlacement `json:"placements" validate:"required,min=1,dive"`
}

func toPlayerDTO(p sqlc.GamePlayer) playerDTO {
	return playerDTO{
		ID:        p.ID,
		UserID:    p.UserID,
		IsBot:     p.IsBot,
		Ready:     p.Ready,
		Active:    p.Active,
		TurnOrder: p.TurnOrder,
		Score:     p.Score,
	}
}

func toMoveDTO(m sqlc.Move) moveDTO {
	return moveDTO{
		ID:         m.ID,
		PlayerID:   m.PlayerID,
		TurnNumber: m.TurnNumber,
		Type:       m.MoveType,
		Payload:    m.Payload,
	}
}

func toGameDTO(s *game.Snapshot) gameDTO {
	players := make([]playerDTO, 0, len(s.Players))
	for _, p := range s.Players {
		players = append(players, toPlayerDTO(p))
	}
	moves := make([]moveDTO, 0, len(s.Moves))
	for _, m := range s.Moves {
		moves = append(moves, toMoveDTO(m))
	}
	return gameDTO{
		ID:                 s.Game.ID,
		State:              s.Game.State,
		Language:           s.Game.LanguageCode,
		Board:              s.Game.BoardName,
		CurrentPlayerIndex: s.Game.CurrentPlayerIndex,
		Players:            players,
		Moves:              moves,
	}
}

// ---- Handlers ----

func (h *GameHandler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req createGameRequest
	if !httpx.BindJSON(w, r, &req) {
		return
	}
	snapshot, err := h.games.Create(r.Context(), userID, req.Language, req.Board)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toGameDTO(snapshot))
}

func (h *GameHandler) listMine(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	games, err := h.games.ListForUser(r.Context(), userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	out := make([]gameSummaryDTO, 0, len(games))
	for _, g := range games {
		out = append(out, gameSummaryDTO{
			ID:       g.ID,
			State:    g.State,
			Language: g.LanguageCode,
			Board:    g.BoardName,
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}

type gameSummaryDTO struct {
	ID       int64  `json:"id"`
	State    string `json:"state"`
	Language string `json:"language"`
	Board    string `json:"board"`
}

func (h *GameHandler) get(w http.ResponseWriter, r *http.Request) {
	gameID, ok := gameIDParam(w, r)
	if !ok {
		return
	}
	snapshot, err := h.games.Get(r.Context(), gameID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toGameDTO(snapshot))
}

func (h *GameHandler) join(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	gameID, ok := gameIDParam(w, r)
	if !ok {
		return
	}
	if err := h.games.Join(r.Context(), gameID, userID); err != nil {
		writeDomainError(w, err)
		return
	}
	snapshot, err := h.games.Get(r.Context(), gameID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toGameDTO(snapshot))
}

func (h *GameHandler) addBot(w http.ResponseWriter, r *http.Request) {
	gameID, ok := gameIDParam(w, r)
	if !ok {
		return
	}
	if err := h.games.AddBot(r.Context(), gameID); err != nil {
		writeDomainError(w, err)
		return
	}
	snapshot, err := h.games.Get(r.Context(), gameID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toGameDTO(snapshot))
}

func (h *GameHandler) ready(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	gameID, ok := gameIDParam(w, r)
	if !ok {
		return
	}
	snapshot, err := h.games.Ready(r.Context(), gameID, userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toGameDTO(snapshot))
}

func (h *GameHandler) applyMove(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	gameID, ok := gameIDParam(w, r)
	if !ok {
		return
	}
	var req applyMoveRequest
	if !httpx.BindJSON(w, r, &req) {
		return
	}
	result, err := h.games.ApplyMove(r.Context(), gameID, userID, game.MoveInput{
		Type:    schmubble.MoveType(req.Type),
		Payload: req.Payload,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, applyMoveResponse{
		Game:         toGameDTO(result.Snapshot),
		NextPlayerID: result.NextPlayerID,
		Finished:     result.Finished,
	})
}

func (h *GameHandler) validate(w http.ResponseWriter, r *http.Request) {
	gameID, ok := gameIDParam(w, r)
	if !ok {
		return
	}
	var req validateRequest
	if !httpx.BindJSON(w, r, &req) {
		return
	}
	res, err := h.games.Validate(r.Context(), gameID, req.Placements)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

// gameIDParam parses the {gameID} path parameter, writing a 400 if invalid.
func gameIDParam(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := chi.URLParam(r, "gameID")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid game id")
		return 0, false
	}
	return id, true
}
