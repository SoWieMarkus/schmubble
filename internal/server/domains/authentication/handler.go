package authentication

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/SoWieMarkus/schmubble/internal/server/domains"
	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) domains.Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/authentication")
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
}

// Handles user login endpoint
func (h *Handler) Login(c *echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	var body loginRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	token, err := h.service.Login(body.Username, body.Password)
	if err != nil {
		return err
	}
	response := tokenResponse{Token: *token}
	return c.JSON(http.StatusOK, response)
}

// Handles user registration endpoint
func (h *Handler) Register(c *echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	var body registerRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.ErrBadRequest
	}

	if err := c.Validate(&body); err != nil {
		return echo.ErrBadRequest
	}

	token, err := h.service.Register(body.Username, body.Password)
	if err != nil {
		return err
	}

	response := tokenResponse{Token: *token}
	return c.JSON(http.StatusOK, response)
}
