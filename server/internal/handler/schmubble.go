package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/middleware"
	"github.com/SoWieMarkus/schmubble/server/internal/services"
	"github.com/labstack/echo/v4"
)

type SchmubbleHandler struct {
	gameService *services.GameService
}

func NewSchmubbleHandler(gameService *services.GameService) *SchmubbleHandler {
	return &SchmubbleHandler{
		gameService: gameService,
	}
}

func (h *SchmubbleHandler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/schmubble")
	group.POST("/create", h.CreateGame)

	invitations := group.Group("/invitations")
	invitations.POST("/answer", h.AnswerGameInvitation)
	invitations.GET("", h.GetGameInvitations)

	moves := group.Group("/move")
	moves.POST("/place", h.PlaceTiles)
	moves.POST("/exchange", h.Exchange)
	moves.POST("/forfeit", h.Forfeit)
	moves.POST("/pass", h.Pass)
}

func (h *SchmubbleHandler) CreateGame(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	b, _ := io.ReadAll(c.Request().Body)

	var body services.CreateGameOptions
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	if err := h.gameService.CreateGame(userID, body); err != nil {
		return err
	}
	return c.NoContent(http.StatusCreated)
}

func (h *SchmubbleHandler) AnswerGameInvitation(c echo.Context) error {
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

	if err := h.gameService.AnswerGameInvitation(body.GameID, userID, body.Accept); err != nil {
		return err
	}
	return c.NoContent(http.StatusOK)
}

func (s *SchmubbleHandler) PlaceTiles(c echo.Context) error {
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

	if err := s.gameService.PlaceTiles(body.GameID, userID, body.Placements); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (s *SchmubbleHandler) Pass(c echo.Context) error {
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

	if err := s.gameService.Pass(body.GameID, userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (s *SchmubbleHandler) Exchange(c echo.Context) error {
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

	if err := s.gameService.ExchangeTiles(body.GameID, userID, body.Tiles); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (s *SchmubbleHandler) Forfeit(c echo.Context) error {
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

	if err := s.gameService.Pass(body.GameID, userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusOK)
}

func (h *SchmubbleHandler) GetGameInvitations(c echo.Context) error {
	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	invitations, err := h.gameService.GetGameInvitationsByUserID(userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, invitations)
}
