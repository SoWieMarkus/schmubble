package level

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/game"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Post("/levels/sync", h.sync)
	r.Get("/levels/scores", h.scores)
	r.Route("/levels/{language}", func(r chi.Router) {
		r.Get("/", h.list)
		r.Route("/{number}", func(r chi.Router) {
			r.Get("/", h.get)
			r.Get("/friends", h.friends)
			r.Post("/preview", h.preview)
			r.Post("/attempts", h.submit)
		})
	})
}

// list returns the single player levels of a language with the best move of
// the logged in user in each.
//
//	@Summary	Levels
//	@Tags		levels
//	@Produce	json
//	@Param		language	path		string	true	"language code"	example(de)
//	@Success	200			{object}	httpx.ListDoc{items=[]LevelSummaryResponse}
//	@Failure	404			{object}	httpx.Problem
//	@Router		/levels/{language} [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "language")
	list, err := h.service.List(r.Context(), auth.CurrentUser(r).UserID, code)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]LevelSummaryResponse, len(list))
	for i, s := range list {
		items[i] = toSummaryResponse(code, s)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[LevelSummaryResponse]{Items: items})
}

// get returns a level to play: board, tiles on it, rack and medal thresholds.
//
//	@Summary	Level
//	@Tags		levels
//	@Produce	json
//	@Param		language	path		string	true	"language code"	example(de)
//	@Param		number		path		int		true	"level number"
//	@Success	200			{object}	LevelResponse
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Router		/levels/{language}/{number} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "language")
	number, err := httpx.PathID(r, "number")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	d, err := h.service.Get(r.Context(), auth.CurrentUser(r).UserID, code, int(number))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toLevelResponse(code, d))
}

// friends ranks the best scores of the logged in user and their friends in a
// level. Only players who played it are listed, their moves stay private.
//
//	@Summary	Level ranking among friends
//	@Tags		levels
//	@Produce	json
//	@Param		language	path		string	true	"language code"	example(de)
//	@Param		number		path		int		true	"level number"
//	@Success	200			{object}	httpx.ListDoc{items=[]RankingResponse}
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Router		/levels/{language}/{number}/friends [get]
func (h *Handler) friends(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "language")
	number, err := httpx.PathID(r, "number")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	list, err := h.service.Friends(r.Context(), auth.CurrentUser(r).UserID, code, int(number))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]RankingResponse, len(list))
	for i, rk := range list {
		items[i] = toRankingResponse(rk)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[RankingResponse]{Items: items})
}

// preview checks and scores a move in a level without recording it.
// Invalid placements answer 200 with valid false and a code.
//
//	@Summary	Preview a move in a level
//	@Tags		levels
//	@Accept		json
//	@Produce	json
//	@Param		language	path		string				true	"language code"	example(de)
//	@Param		number		path		int					true	"level number"
//	@Param		body		body		game.PreviewBody	true	"tiles to place"
//	@Success	200			{object}	game.PreviewResponse
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Router		/levels/{language}/{number}/preview [post]
func (h *Handler) preview(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "language")
	number, err := httpx.PathID(r, "number")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[game.PreviewBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	p, err := h.service.Preview(r.Context(), code, int(number), toInputs(body.Placements))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	resp := game.PreviewResponse{Valid: p.Valid, Score: p.Score, Words: p.Words}
	if p.Error != nil {
		resp.Error = &game.MoveErrorResponse{Code: p.Error.Code, Word: p.Error.Word}
	}
	httpx.JSON(w, http.StatusOK, resp)
}

// submit plays a move in a level. The score earns a medal, and the move is
// kept when it beats the user's best. Levels can be replayed any time.
//
//	@Summary	Play a level
//	@Tags		levels
//	@Accept		json
//	@Produce	json
//	@Param		language	path		string				true	"language code"	example(de)
//	@Param		number		path		int					true	"level number"
//	@Param		body		body		game.PreviewBody	true	"tiles to place"
//	@Success	200			{object}	AttemptResponse
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Failure	422			{object}	httpx.Problem	"invalid placement, the code tells why"
//	@Router		/levels/{language}/{number}/attempts [post]
func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "language")
	number, err := httpx.PathID(r, "number")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[game.PreviewBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	a, err := h.service.Submit(r.Context(), auth.CurrentUser(r).UserID, code, int(number), toInputs(body.Placements))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toAttemptResponse(a))
}

// sync records levels played offline. Every attempt is checked again with
// the dictionary the client used, as long as that dictionary is current or
// was replaced less than 90 days ago. Each attempt gets its own result.
//
//	@Summary	Sync levels played offline
//	@Tags		levels
//	@Accept		json
//	@Produce	json
//	@Param		body	body		SyncBody	true	"attempts played offline"
//	@Success	200		{object}	httpx.ListDoc{items=[]SyncResultResponse}
//	@Failure	400		{object}	httpx.Problem
//	@Router		/levels/sync [post]
func (h *Handler) sync(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SyncBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	attempts := make([]OfflineAttempt, len(body.Attempts))
	for i, a := range body.Attempts {
		attempts[i] = OfflineAttempt{
			ID:           a.ID,
			Language:     a.Language,
			Level:        a.Level,
			PositionID:   a.PositionID,
			DictionaryID: a.DictionaryID,
			Placements:   toInputs(a.Placements),
			PlayedAt:     a.PlayedAt,
		}
	}
	results, err := h.service.Sync(r.Context(), auth.CurrentUser(r).UserID, attempts)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]SyncResultResponse, len(results))
	for i, res := range results {
		items[i] = toSyncResultResponse(res)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[SyncResultResponse]{Items: items})
}

// scores returns the best moves of the logged in user in every language
// that changed after since, oldest change first. Without since it returns
// all of them. Request again with the returned cursor while more is true.
//
//	@Summary	Best scores changed since
//	@Tags		levels
//	@Produce	json
//	@Param		since	query		string	false	"RFC 3339 time, the cursor of the previous response"
//	@Success	200		{object}	ScoreChangesResponse
//	@Failure	400		{object}	httpx.Problem
//	@Router		/levels/scores [get]
func (h *Handler) scores(w http.ResponseWriter, r *http.Request) {
	since, err := queryTime(r, "since")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	page, err := h.service.ScoresSince(r.Context(), auth.CurrentUser(r).UserID, since)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toScoreChangesResponse(page))
}

func toInputs(body []game.PlacementBody) []game.PlacementInput {
	inputs := make([]game.PlacementInput, len(body))
	for i, p := range body {
		inputs[i] = game.PlacementInput(p)
	}
	return inputs
}

// queryTime parses an optional RFC 3339 time query parameter. It returns the
// zero time when the parameter is missing.
func queryTime(r *http.Request, name string) (time.Time, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return time.Time{}, nil
	}
	v, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, httpx.BadRequest("invalid_query", name+" must be an RFC 3339 time")
	}
	return v, nil
}
