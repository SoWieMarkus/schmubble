package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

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

func (h *GameHandler) RegisterRoutes(router *echo.Group, authMiddleware echo.MiddlewareFunc) {
	group := router.Group("/game")
	group.POST("/create", h.CreateGame, authMiddleware)
	group.POST("/invitation/answer", h.AnswerGameInvitation, authMiddleware)
	group.GET("/running", h.GetRunningGamesOfUser, authMiddleware)
	group.GET("/invitations", h.GetGameInvitations, authMiddleware)
	group.GET("/:id", h.GetGameById, authMiddleware)
}

func (h *GameHandler) CreateGame(c echo.Context) error {
	userID, ok := c.Get("user_id").(int64)
	if !ok {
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
		slog.Error("failed to create game", "error", err)
		return echo.ErrBadRequest
	}
	return c.NoContent(http.StatusCreated)
}

func (h *GameHandler) AnswerGameInvitation(c echo.Context) error {
	userID, ok := c.Get("user_id").(int64)
	if !ok {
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
		return echo.ErrInternalServerError
	}
	return c.NoContent(http.StatusOK)
}

func (h *GameHandler) GetGameById(c echo.Context) error {
	gameID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return echo.ErrBadRequest
	}
	game := h.gameService.GetGameById(gameID)
	if game == nil {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, game)
}

func (h *GameHandler) GetGameInvitations(c echo.Context) error {
	userID, ok := c.Get("user_id").(int64)
	if !ok {
		return echo.ErrUnauthorized
	}

	invitations := h.gameService.GetGameInvitations(userID)
	return c.JSON(http.StatusOK, invitations)
}

func (h *GameHandler) GetRunningGamesOfUser(c echo.Context) error {
	userID, ok := c.Get("user_id").(int64)
	if !ok {
		return echo.ErrUnauthorized
	}

	games := h.gameService.GetRunningGamesOfUser(userID)
	return c.JSON(http.StatusOK, games)
}
