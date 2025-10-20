package handler

import (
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
}

func (h *GameHandler) CreateGame(c echo.Context) error {
	return c.NoContent(http.StatusCreated)
}
