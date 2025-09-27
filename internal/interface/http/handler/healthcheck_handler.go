package handler

import (
	"go-ms-template/internal/infra/telemetry/healthcheck"
	"net/http"

	"github.com/labstack/echo/v4"
)

type HealthCheckHandler struct{}

func NewHealthCheckHandler() *HealthCheckHandler {
	return &HealthCheckHandler{}
}

func (h *HealthCheckHandler) RegisterRoutes(e *echo.Echo) {
	e.GET("/health", h.GetStatus)
}

func (h *HealthCheckHandler) GetStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, healthcheck.Status())
}
