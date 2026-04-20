package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/fluke/check-hardware-windows/backend/internal/api/http"
	"github.com/fluke/check-hardware-windows/backend/internal/config"
	"github.com/fluke/check-hardware-windows/backend/internal/service/hardware"
	"github.com/fluke/check-hardware-windows/backend/internal/webui"
)

// Server wraps HTTP server lifecycle.
type Server struct {
	httpServer *http.Server
	hub        *httpapi.Hub
	cfg        config.Config
	logger     *log.Logger
}

// New creates an initialized server.
func New(cfg config.Config, logger *log.Logger) (*Server, error) {
	setupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collector, err := hardware.NewCollector(setupCtx)
	if err != nil {
		return nil, fmt.Errorf("create hardware collector: %w", err)
	}

	hub := httpapi.NewHub(collector, logger, cfg.CORSOrigin)
	handler := httpapi.NewHandler(collector, hub, logger)
	router := http.NewServeMux()
	handler.RegisterRoutes(router)

	uiHandler, err := webui.NewHandler()
	if err != nil {
		return nil, fmt.Errorf("create web ui handler: %w", err)
	}

	router.Handle("/", uiHandler)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           withCORS(cfg.CORSOrigin, router),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
		hub:        hub,
		cfg:        cfg,
		logger:     logger,
	}, nil
}

// Start runs HTTP and WebSocket broadcasting loops.
func (s *Server) Start(ctx context.Context) error {
	go s.hub.Run(ctx, s.cfg.StreamInterval)
	if s.cfg.OpenBrowser {
		go func() {
			time.Sleep(1200 * time.Millisecond)
			url := "http://localhost:" + s.cfg.Port
			if err := openBrowser(url); err != nil {
				s.logger.Printf("open browser failed: %v", err)
			}
		}()
	}

	s.logger.Printf("server listening on http://localhost:%s", s.cfg.Port)

	err := s.httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func withCORS(allowedOrigin string, next http.Handler) http.Handler {
	origin := allowedOrigin
	if origin == "" {
		origin = "*"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
