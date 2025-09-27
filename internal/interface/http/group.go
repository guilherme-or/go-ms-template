package http

import "github.com/labstack/echo/v4"

type HandlerGroup interface {
	RegisterRoutes(e *echo.Echo)
}
