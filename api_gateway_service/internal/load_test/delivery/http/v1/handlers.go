package v1

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"

	"github.com/go-playground/validator"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"

	"github.com/Maksim646/load_test/api_gateway_service/config"
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/commands"
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/dto"
	"github.com/Maksim646/load_test/api_gateway_service/internal/load_test/service"
	"github.com/Maksim646/load_test/pkg/logger"
	"github.com/Maksim646/load_test/pkg/tracing"
)

type LoadTestHandlers struct {
	group    *echo.Group
	log      logger.Logger
	ps       *service.LoadTestService
	upgrader websocket.Upgrader

	mu    sync.Mutex
	conns map[string]map[*websocket.Conn]struct{}
}

func NewLoadTestHandlers(
	group *echo.Group,
	log logger.Logger,
	cfg *config.Config,
	ps *service.LoadTestService,
	v *validator.Validate,
) *LoadTestHandlers {
	return &LoadTestHandlers{
		group: group,
		//cfg:   cfg,
		log: log,
		ps:  ps,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		conns: make(map[string]map[*websocket.Conn]struct{}),
	}
}

func RandomID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// StartRecorder
// @Summary Start Recorder
// @Description Start Recorder
// @Tags Recorder
// @Accept json
// @Produce json
// @Param request body dto.RecorderSession true "Recorder input data"
// @Success 201 {object} dto.StartRecorderResponseDto
// @Router /load_test/recorder/start [post]
func (h *LoadTestHandlers) StartRecorder() echo.HandlerFunc {

	type req struct {
		SessionID string `json:"session_id" example:"sess-abc123"`
		Host      string `json:"host" example:"localhost"`
		Port      int    `json:"port" example:"8080"`
	}

	return func(c echo.Context) error {
		ctx, span := tracing.StartHttpServerTracerSpan(c, "recorder.startRecorder")
		defer span.Finish()

		var r req
		if err := c.Bind(&r); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
		}
		if r.SessionID == "" {
			r.SessionID = "sess-" + RandomID()
		}

		recorderDto := &dto.RecorderSession{
			SessionID: r.SessionID,
			Host:      r.Host,
			Port:      r.Port,
		}
		err := h.ps.Commands.Recorder.StartRecorderHandler(ctx, commands.NewRecorderCommand(recorderDto))
		if err != nil {
			return c.JSON(http.StatusConflict, map[string]string{"error": "session already exists", "session_id": r.SessionID})
		}
		return c.JSON(http.StatusOK, map[string]string{"session_id": r.SessionID})
	}
}

// StopRecorder godoc
// @Summary Stop a recorder session
// @Description Stops an active recorder session and closes all WebSocket connections.
// @Tags Recorder
// @Accept json
// @Produce json
// @Param request body dto.StopRecorderRequestDto true "Recorder stop request"
// @Success 200 {object} map[string]string "Returns status stopped"
// @Failure 400 {object} map[string]string "session_id required"
// @Failure 404 {object} map[string]string "Session not found"
// @Router /load_test/recorder/stop [post]
func (h *LoadTestHandlers) StopRecorder() echo.HandlerFunc {
	type req struct {
		SessionID string `json:"session_id"`
	}
	return func(c echo.Context) error {

		ctx, span := tracing.StartHttpServerTracerSpan(c, dto.StopRecorderCtx)
		defer span.Finish()

		var r req
		if err := c.Bind(&r); err != nil || r.SessionID == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": dto.SessionIdRequiredError.Error()})
		}

		h.mu.Lock()
		if conns, ok := h.conns[r.SessionID]; ok {
			for conn := range conns {
				_ = conn.Close()
			}
			delete(h.conns, r.SessionID)
		}
		h.mu.Unlock()

		err := h.ps.Commands.Recorder.StopRecorderHandler(ctx, commands.NewRecorderCommand(&dto.RecorderSession{
			SessionID: r.SessionID,
		}))

		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": dto.SessionNotExistsError.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": dto.RecorderStopped})
	}
}
