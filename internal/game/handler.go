package game

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/apperr"
	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/games", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Route("/{gameID}", func(r chi.Router) {
			r.Get("/", h.get)
			r.Get("/moves", h.moves)
			r.Post("/moves", h.play)
			r.Get("/moves/{turn}/analysis", h.analysis)
			r.Post("/preview", h.preview)
			r.Get("/assist", h.assist)
			r.Post("/accept", h.accept)
			r.Post("/decline", h.decline)
			r.Post("/cancel", h.cancel)
			r.Post("/emote", h.emote)
		})
	})
}

// list returns the games of the logged in user.
//
//	@Summary	My games
//	@Tags		games
//	@Produce	json
//	@Param		filter	query		string	false	"active (default) or finished"	Enums(active, finished)
//	@Success	200		{object}	httpx.ListDoc{items=[]GameSummaryResponse}
//	@Router		/games [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	filter, err := httpx.QueryEnum(r, "filter", string(FilterActive), string(FilterFinished))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	views, err := h.service.List(r.Context(), auth.CurrentUser(r).UserID, Filter(filter))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]GameSummaryResponse, len(views))
	for i, v := range views {
		items[i] = v.Summary()
	}
	httpx.JSON(w, http.StatusOK, httpx.List[GameSummaryResponse]{Items: items})
}

// create starts a game with friends and bots. Friends get an invitation,
// the game begins once all of them answered.
//
//	@Summary	Create a game
//	@Tags		games
//	@Accept		json
//	@Produce	json
//	@Param		body	body		CreateGameBody	true	"language, board and opponents"
//	@Success	201		{object}	CreateGameResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Router		/games [post]
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[CreateGameBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	opponents := make([]Opponent, len(body.Opponents))
	for i, o := range body.Opponents {
		if (o.UserID == 0) == (o.Bot == "") {
			httpx.Error(w, r, apperr.Invalid("invalid_opponent", "every opponent needs either a userId or a bot"))
			return
		}
		opponents[i] = Opponent(o)
	}
	opts := assist.Options{}
	if body.Assists != nil {
		opts = assist.Options(*body.Assists)
	}
	id, err := h.service.Create(r.Context(), auth.CurrentUser(r).UserID, body.Language, body.Board, opponents, opts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, CreateGameResponse{ID: id})
}

// get returns the full state of a game: board, players, your rack.
//
//	@Summary	Game state
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Success	200		{object}	GameResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Router		/games/{gameID} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.respondWithGame(w, r, http.StatusOK)
}

// moves returns the move history.
//
//	@Summary	Move history
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Success	200		{object}	httpx.ListDoc{items=[]MoveResponse}
//	@Failure	403		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Router		/games/{gameID}/moves [get]
func (h *Handler) moves(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	v, err := h.service.View(r.Context(), auth.CurrentUser(r).UserID, gameID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.List[MoveResponse]{Items: v.Moves()})
}

// analysis returns the rack and the best possible move at a turn of a
// finished game. Every player may look at every move.
//
//	@Summary	Analysis of a move
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Param		turn	path		int	true	"turn number of the move"
//	@Success	200		{object}	MoveAnalysisResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem	"the game still runs or the move was not recorded"
//	@Router		/games/{gameID}/moves/{turn}/analysis [get]
func (h *Handler) analysis(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	// Not PathID: turns count from 0.
	turn, err := strconv.ParseInt(chi.URLParam(r, "turn"), 10, 64)
	if err != nil {
		httpx.Error(w, r, ErrMoveNotFound)
		return
	}
	a, err := h.service.AnalyzeMove(r.Context(), auth.CurrentUser(r).UserID, gameID, turn)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toMoveAnalysisResponse(a, int(turn)))
}

// play makes a move: place tiles, exchange tiles, pass or forfeit. Forfeit
// works at any time, the other moves only on your turn.
//
//	@Summary	Make a move
//	@Tags		games
//	@Accept		json
//	@Produce	json
//	@Param		gameID	path		int			true	"game id"
//	@Param		body	body		MoveBody	true	"move"
//	@Success	200		{object}	GameResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Failure	422		{object}	httpx.Problem	"invalid placement, the code tells why"
//	@Router		/games/{gameID}/moves [post]
func (h *Handler) play(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[MoveBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	input := MoveInput{Type: match.MoveType(body.Type), Placements: toPlacementInputs(body.Placements)}
	for _, t := range body.Tiles {
		input.Exchange = append(input.Exchange, TileInput(t))
	}
	if err := h.service.Play(r.Context(), auth.CurrentUser(r).UserID, gameID, input); err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondWithGame(w, r, http.StatusOK)
}

// preview checks whether tiles can be placed like this and what they score,
// without playing them.
//
//	@Summary	Preview a placement
//	@Tags		games
//	@Accept		json
//	@Produce	json
//	@Param		gameID	path		int			true	"game id"
//	@Param		body	body		PreviewBody	true	"tiles to place"
//	@Success	200		{object}	PreviewResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Router		/games/{gameID}/preview [post]
func (h *Handler) preview(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[PreviewBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	p, err := h.service.Preview(r.Context(), auth.CurrentUser(r).UserID, gameID, toPlacementInputs(body.Placements))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	resp := PreviewResponse{Valid: p.Valid, Score: p.Score, Words: p.Words}
	if p.Error != nil {
		resp.Error = &MoveErrorResponse{Code: p.Error.Code, Word: p.Error.Word}
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// assist returns the help for your turn in a game created with assists.
//
//	@Summary	Assists for your turn
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Success	200		{object}	AssistResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Router		/games/{gameID}/assist [get]
func (h *Handler) assist(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	a, err := h.service.Assist(r.Context(), auth.CurrentUser(r).UserID, gameID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, AssistResponse(a))
}

// accept accepts an invitation.
//
//	@Summary	Accept an invitation
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Success	200		{object}	GameResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Router		/games/{gameID}/accept [post]
func (h *Handler) accept(w http.ResponseWriter, r *http.Request) {
	h.action(w, r, h.service.Accept)
}

// decline declines an invitation.
//
//	@Summary	Decline an invitation
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Success	200		{object}	GameResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Router		/games/{gameID}/decline [post]
func (h *Handler) decline(w http.ResponseWriter, r *http.Request) {
	h.action(w, r, h.service.Decline)
}

// cancel abandons a game that has not started. Only the creator can.
//
//	@Summary	Cancel a game
//	@Tags		games
//	@Produce	json
//	@Param		gameID	path		int	true	"game id"
//	@Success	200		{object}	GameResponse
//	@Failure	403		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Router		/games/{gameID}/cancel [post]
func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	h.action(w, r, h.service.Cancel)
}

// emote sends a reaction to the other players of a running game. It is
// only pushed live over the websocket and not stored.
//
//	@Summary	Send an emote
//	@Tags		games
//	@Accept		json
//	@Param		gameID	path	int			true	"game id"
//	@Param		body	body	EmoteBody	true	"emote"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem
//	@Failure	403	{object}	httpx.Problem
//	@Failure	409	{object}	httpx.Problem
//	@Failure	429	{object}	httpx.Problem	"one emote per EmoteCooldown"
//	@Router		/games/{gameID}/emote [post]
func (h *Handler) emote(w http.ResponseWriter, r *http.Request) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[EmoteBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.Emote(r.Context(), auth.CurrentUser(r).UserID, gameID, body.Emote); err != nil {
		httpx.Error(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) action(w http.ResponseWriter, r *http.Request, fn func(ctx context.Context, userID, gameID int64) error) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := fn(r.Context(), auth.CurrentUser(r).UserID, gameID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.respondWithGame(w, r, http.StatusOK)
}

func (h *Handler) respondWithGame(w http.ResponseWriter, r *http.Request, status int) {
	gameID, err := httpx.PathID(r, "gameID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	v, err := h.service.View(r.Context(), auth.CurrentUser(r).UserID, gameID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, status, v.Response())
}

func toPlacementInputs(body []PlacementBody) []PlacementInput {
	inputs := make([]PlacementInput, len(body))
	for i, p := range body {
		inputs[i] = PlacementInput(p)
	}
	return inputs
}
