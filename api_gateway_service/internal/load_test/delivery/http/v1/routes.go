package v1

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *LoadTestHandlers) MapRoutes() {
	h.group.POST("/recorder/start", h.StartRecorder())
	h.group.POST("/recorder/stop", h.StopRecorder())
	h.group.Any("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, "OK")
	})
}
