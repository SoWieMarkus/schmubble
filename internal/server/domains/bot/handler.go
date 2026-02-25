package bot

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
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
	group := router.Group("/bot")
	group.GET("/:id", h.getBotByID)
	group.GET("", h.getAllBots)
}

func (h *Handler) getBotByID(c *echo.Context) error {
	botID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || botID == 0 {
		return echo.ErrBadRequest
	}
	bot, err := h.service.GetBotByID(botID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, bot)
}

func (h *Handler) getAllBots(c *echo.Context) error {
	bots, err := h.service.GetAllBots()
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, bots)
}
