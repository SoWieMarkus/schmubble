package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/SoWieMarkus/schmubble/server/internal/services"
	"github.com/labstack/echo/v4"
)

type GameHandler struct {
	gameService *services.GameService
}

func NewGameHandler(gameService *services.GameService) *GameHandler {
	return &GameHandler{
		gameService: gameService,
	}
}

func (h *GameHandler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/game")
	group.POST("/create", h.CreateGame)
	group.POST("/invitation/answer", h.AnswerGameInvitation)
}

func (h *GameHandler) CreateGame(c echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	var body services.CreateGameOptions
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	// TODO: Get userID from auth context
	var userID int64
	if err := h.gameService.CreateGame(userID, body); err != nil {
		return echo.ErrInternalServerError
	}
	return c.NoContent(http.StatusCreated)
}

func (h *GameHandler) AnswerGameInvitation(c echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	type AnswerInvitationRequestBody struct {
		GameID int64 `json:"game_id" validate:"required"`
		Accept bool  `json:"accept" validate:"required"`
	}
	var body AnswerInvitationRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	// TODO: Get userID from auth context
	var userID int64
	if err := h.gameService.AnswerGameInvitation(body.GameID, userID, body.Accept); err != nil {
		return echo.ErrInternalServerError
	}
	return c.NoContent(http.StatusOK)
}
