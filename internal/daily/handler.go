package daily

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/game"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
)

// monthLayout is how months are written in the API.
const monthLayout = "2006-01"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/daily", h.overview)
	r.Get("/daily/calendar", h.calendar)
	r.Route("/daily/{language}/{date}", func(r chi.Router) {
		r.Get("/", h.get)
		r.Get("/friends", h.friends)
		r.Post("/preview", h.preview)
		r.Post("/attempts", h.submit)
	})
}

// overview returns the daily challenges of today and yesterday in every
// language, the streak of the logged in user and the events around today.
// Events the user completed are rewarded by this request.
//
//	@Summary	Daily challenges
//	@Tags		daily
//	@Produce	json
//	@Success	200	{object}	OverviewResponse
//	@Router		/daily [get]
func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	o, err := h.service.Overview(r.Context(), auth.CurrentUser(r).UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toOverviewResponse(o))
}

// calendar returns the daily challenges of a month up to today in every
// language, with the best moves of the logged in user. The score of the best
// possible move is missing for today.
//
//	@Summary	Daily challenges of a month
//	@Tags		daily
//	@Produce	json
//	@Param		month	query		string	false	"month, YYYY-MM, the current one by default"	example(2026-12)
//	@Success	200		{object}	CalendarResponse
//	@Failure	400		{object}	httpx.Problem	"invalid_month"
//	@Router		/daily/calendar [get]
func (h *Handler) calendar(w http.ResponseWriter, r *http.Request) {
	month := h.service.CurrentMonth()
	if raw := r.URL.Query().Get("month"); raw != "" {
		var err error
		if month, err = time.Parse(monthLayout, raw); err != nil {
			httpx.Error(w, r, ErrInvalidMonth)
			return
		}
	}
	c, err := h.service.Calendar(r.Context(), auth.CurrentUser(r).UserID, month)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toCalendarResponse(c))
}

// get returns the daily challenge of a language on a day. Days to come are
// not found. Once the day is over the best possible move and the standing of
// the user among all players are revealed.
//
//	@Summary	Daily challenge
//	@Tags		daily
//	@Produce	json
//	@Param		language	path		string	true	"language code"			example(de)
//	@Param		date		path		string	true	"UTC day, YYYY-MM-DD"	example(2026-12-01)
//	@Success	200			{object}	ChallengeResponse
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Router		/daily/{language}/{date} [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	code, day, err := params(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	d, err := h.service.Get(r.Context(), auth.CurrentUser(r).UserID, code, day)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toChallengeResponse(d))
}

// friends ranks the best moves of the logged in user and their friends in a
// daily challenge, with their words and tiles. It is revealed the day after.
//
//	@Summary	Daily challenge ranking among friends
//	@Tags		daily
//	@Produce	json
//	@Param		language	path		string	true	"language code"			example(de)
//	@Param		date		path		string	true	"UTC day, YYYY-MM-DD"	example(2026-12-01)
//	@Success	200			{object}	httpx.ListDoc{items=[]RankingResponse}
//	@Failure	400			{object}	httpx.Problem
//	@Failure	403			{object}	httpx.Problem	"daily_not_revealed"
//	@Failure	404			{object}	httpx.Problem
//	@Router		/daily/{language}/{date}/friends [get]
func (h *Handler) friends(w http.ResponseWriter, r *http.Request) {
	code, day, err := params(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	list, err := h.service.Friends(r.Context(), auth.CurrentUser(r).UserID, code, day)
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

// preview checks and scores a move in the daily challenge of today without
// recording it. Invalid placements answer 200 with valid false and a code.
//
//	@Summary	Preview a move in a daily challenge
//	@Tags		daily
//	@Accept		json
//	@Produce	json
//	@Param		language	path		string				true	"language code"			example(de)
//	@Param		date		path		string				true	"UTC day, YYYY-MM-DD"	example(2026-12-01)
//	@Param		body		body		game.PreviewBody	true	"tiles to place"
//	@Success	200			{object}	game.PreviewResponse
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem	"daily_closed"
//	@Router		/daily/{language}/{date}/preview [post]
func (h *Handler) preview(w http.ResponseWriter, r *http.Request) {
	code, day, err := params(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[game.PreviewBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	p, err := h.service.Preview(r.Context(), code, day, toInputs(body.Placements))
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

// submit plays a move in the daily challenge of today. The best move is
// kept, the challenge can be played again until the day is over.
//
//	@Summary	Play a daily challenge
//	@Tags		daily
//	@Accept		json
//	@Produce	json
//	@Param		language	path		string				true	"language code"			example(de)
//	@Param		date		path		string				true	"UTC day, YYYY-MM-DD"	example(2026-12-01)
//	@Param		body		body		game.PreviewBody	true	"tiles to place"
//	@Success	200			{object}	AttemptResponse
//	@Failure	400			{object}	httpx.Problem
//	@Failure	404			{object}	httpx.Problem
//	@Failure	409			{object}	httpx.Problem	"daily_closed"
//	@Failure	422			{object}	httpx.Problem	"invalid placement, the code tells why"
//	@Router		/daily/{language}/{date}/attempts [post]
func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	code, day, err := params(r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	body, err := httpx.Decode[game.PreviewBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	a, err := h.service.Submit(r.Context(), auth.CurrentUser(r).UserID, code, day, toInputs(body.Placements))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toAttemptResponse(a))
}

func params(r *http.Request) (string, time.Time, error) {
	day, err := pkgdaily.ParseDate(chi.URLParam(r, "date"))
	if err != nil {
		return "", time.Time{}, ErrInvalidDate
	}
	return chi.URLParam(r, "language"), day, nil
}

func toInputs(body []game.PlacementBody) []game.PlacementInput {
	inputs := make([]game.PlacementInput, len(body))
	for i, p := range body {
		inputs[i] = game.PlacementInput(p)
	}
	return inputs
}
