package httpapi

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/fluke/check-hardware-windows/backend/internal/model"
	"github.com/fluke/check-hardware-windows/backend/internal/service/hardware"
	"github.com/gorilla/websocket"
)

// Hub handles WebSocket connections and broadcasts realtime snapshots.
type Hub struct {
	collector    *hardware.Collector
	logger       *log.Logger
	mu           sync.RWMutex
	clients      map[*websocket.Conn]struct{}
	upgrader     websocket.Upgrader
	writeTimeout time.Duration
}

// NewHub creates a new WebSocket hub.
func NewHub(collector *hardware.Collector, logger *log.Logger, allowedOrigin string) *Hub {
	return &Hub{
		collector: collector,
		logger:    logger,
		clients:   make(map[*websocket.Conn]struct{}),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     func(r *http.Request) bool { return isAllowedWebSocketOrigin(r, allowedOrigin) },
		},
		writeTimeout: 3 * time.Second,
	}
}

func isAllowedWebSocketOrigin(r *http.Request, allowedOrigin string) bool {
	if allowedOrigin == "" || allowedOrigin == "*" {
		return true
	}

	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	if origin == allowedOrigin {
		return true
	}

	if isSameOrigin(origin, r.Host) {
		return true
	}

	return false
}

func isSameOrigin(origin string, host string) bool {
	parsedOrigin, err := url.Parse(origin)
	if err != nil {
		return false
	}

	if parsedOrigin.Scheme != "http" && parsedOrigin.Scheme != "https" {
		return false
	}

	return parsedOrigin.Host == host
}

// HandleHardwareStream upgrades an HTTP request to a WebSocket stream.
func (h *Hub) HandleHardwareStream(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Printf("websocket upgrade failed: %v", err)
		return
	}

	initialCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	if writeErr := h.writeSnapshotToClient(initialCtx, conn); writeErr != nil {
		cancel()
		_ = conn.Close()
		h.logger.Printf("write initial snapshot failed: %v", writeErr)
		return
	}
	cancel()

	h.addClient(conn)
	h.logger.Printf("websocket client connected: %s", r.RemoteAddr)

	go h.readLoop(conn)
}

// Run starts the broadcast loop until ctx is done.
func (h *Hub) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			h.closeAllClients()
			return
		case <-ticker.C:
			h.broadcastSnapshot(ctx)
		}
	}
}

func (h *Hub) readLoop(conn *websocket.Conn) {
	defer func() {
		h.removeClient(conn)
		_ = conn.Close()
	}()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (h *Hub) broadcastSnapshot(ctx context.Context) {
	clients := h.listClients()
	if len(clients) == 0 {
		return
	}

	snapshotCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	payload, err := h.buildPayload(snapshotCtx)
	cancel()
	if err != nil {
		h.logger.Printf("build snapshot payload failed: %v", err)
		return
	}

	for _, client := range clients {
		if writeErr := h.writePayload(client, payload); writeErr != nil {
			h.removeClient(client)
			_ = client.Close()
		}
	}
}

func (h *Hub) buildPayload(ctx context.Context) (apiResponse[model.HardwareSnapshot], error) {
	snapshot, err := h.collector.Snapshot(ctx)
	if err != nil {
		return apiResponse[model.HardwareSnapshot]{}, err
	}

	return apiResponse[model.HardwareSnapshot]{
		Message: "hardware snapshot",
		Data:    snapshot,
	}, nil
}

func (h *Hub) writeSnapshotToClient(ctx context.Context, conn *websocket.Conn) error {
	payload, err := h.buildPayload(ctx)
	if err != nil {
		return err
	}

	return h.writePayload(conn, payload)
}

func (h *Hub) writePayload(conn *websocket.Conn, payload apiResponse[model.HardwareSnapshot]) error {
	if err := conn.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
		return err
	}

	return conn.WriteJSON(payload)
}

func (h *Hub) addClient(conn *websocket.Conn) {
	h.mu.Lock()
	h.clients[conn] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) removeClient(conn *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, conn)
	h.mu.Unlock()
}

func (h *Hub) listClients() []*websocket.Conn {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients := make([]*websocket.Conn, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}

	return clients
}

func (h *Hub) closeAllClients() {
	clients := h.listClients()
	for _, client := range clients {
		h.removeClient(client)
		_ = client.Close()
	}
}
