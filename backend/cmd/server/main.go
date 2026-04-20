package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fluke/check-hardware-windows/backend/internal/config"
	"github.com/fluke/check-hardware-windows/backend/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "[hardware-server] ", log.LstdFlags|log.Lshortfile)

	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("load config: %v", err)
	}

	svc, err := server.New(cfg, logger)
	if err != nil {
		logger.Fatalf("create server: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if shutdownErr := svc.Shutdown(shutdownCtx); shutdownErr != nil {
			logger.Printf("shutdown failed: %v", shutdownErr)
		}
	}()

	if err := svc.Start(ctx); err != nil {
		logger.Fatalf("start server: %v", err)
	}
}
