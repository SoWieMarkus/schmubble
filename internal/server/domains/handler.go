package domains

import "github.com/labstack/echo/v5"

type Handler interface {
	RegisterRoutes(group *echo.Group)
}
