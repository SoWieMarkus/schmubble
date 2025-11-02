package schmubble

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/echo/middleware"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/schmubble")
	group.POST("/create", h.CreateGame)

	invitations := group.Group("/invitations")
	invitations.POST("/answer", h.AnswerGameInvitation)

	moves := group.Group("/move")
	moves.POST("/place", h.PlaceTiles)
	moves.POST("/exchange", h.Exchange)
	moves.POST("/forfeit", h.Forfeit)
	moves.POST("/pass", h.Pass)
}

func (h *Handler) CreateGame(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)

	var body CreateGameOptions
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := h.service.CreateGame(userID, body); err != nil {
		return err
	}
	return c.NoContent(http.StatusCreated)
}

func (h *Handler) AnswerGameInvitation(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)

	type AnswerInvitationRequestBody struct {
		GameID int64 `json:"gameId" validate:"required"`
		Accept bool  `json:"accept" validate:"required"`
	}
	var body AnswerInvitationRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := h.service.AnswerGameInvitation(body.GameID, userID, body.Accept); err != nil {
		return err
	}
	return c.NoContent(http.StatusOK)
}

func (s *Handler) PlaceTiles(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)

	type PlaceTilesRequestBody struct {
		GameID     int64                 `json:"gameId" validate:"required"`
		Placements []board.TilePlacement `json:"placements" validate:"required,min=1"`
	}
	var body PlaceTilesRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := s.service.PlaceTiles(body.GameID, userID, body.Placements); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (s *Handler) Pass(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)
	type PassRequestBody struct {
		GameID int64 `json:"gameId" validate:"required"`
	}
	var body PassRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := s.service.Pass(body.GameID, userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (s *Handler) Exchange(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)

	type ExchangeRequestBody struct {
		GameID int64        `json:"gameId" validate:"required"`
		Tiles  []tiles.Tile `json:"tiles" validate:"required,min=1"`
	}
	var body ExchangeRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := s.service.ExchangeTiles(body.GameID, userID, body.Tiles); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (s *Handler) Forfeit(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)
	type ForfeitRequestBody struct {
		GameID int64 `json:"gameId" validate:"required"`
	}
	var body ForfeitRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := s.service.Forfeit(body.GameID, userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}
