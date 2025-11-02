package authentication

import (
	"encoding/json"
	"io"
	"net/http"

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
	group := router.Group("/authentication")
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
}

// Handles user login endpoint
func (h *Handler) Login(c echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	type LoginRequestBody struct {
		Username string `json:"username" validate:"required,min=2,max=32"`
		Password string `json:"password" validate:"required,min=8,max=256"`
	}
	var body LoginRequestBody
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

	response := map[string]string{
		"token": *token,
	}

	return c.JSON(http.StatusOK, response)
}

// Handles user registration endpoint
func (h *Handler) Register(c echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	type RegisterRequestBody struct {
		Username string `json:"username" validate:"required,min=2,max=32"`
		Password string `json:"password" validate:"required,min=8,max=256,password"`
	}

	var body RegisterRequestBody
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

	response := map[string]string{
		"token": *token,
	}

	return c.JSON(http.StatusOK, response)
}
