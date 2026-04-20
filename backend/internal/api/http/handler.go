package httpapi

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/fluke/check-hardware-windows/backend/internal/service/hardware"
)

// Handler wires HTTP routes to hardware services.
type Handler struct {
	collector *hardware.Collector
	hub       *Hub
	logger    *log.Logger
}

// NewHandler creates a new HTTP handler.
func NewHandler(collector *hardware.Collector, hub *Hub, logger *log.Logger) *Handler {
	return &Handler{
		collector: collector,
		hub:       hub,
		logger:    logger,
	}
}

// RegisterRoutes registers all API and WebSocket routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/api/v1/hardware/info", h.hardwareInfo)
	mux.HandleFunc("/ws/hardware", h.hub.HandleHardwareStream)
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, apiResponse[map[string]string]{
		Message: "ok",
		Data: map[string]string{
			"status": "healthy",
		},
	})
}

func (h *Handler) hardwareInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	info, err := h.collector.Info(ctx)
	if err != nil {
		h.logger.Printf("collect hardware info failed: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to collect hardware information")
		return
	}

	writeJSON(w, http.StatusOK, apiResponse[any]{
		Message: "hardware information loaded",
		Data:    info,
	})
}
