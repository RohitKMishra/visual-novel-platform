package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"visual-novel-platform/backend/internal/config"
	"visual-novel-platform/backend/internal/database"
	"visual-novel-platform/backend/internal/server"
	"visual-novel-platform/backend/pkg/logger"
)

func main() {
	logger.Init(slog.LevelInfo)
	cfg := config.Load()
	db := database.New()
	defer db.Close()
	srv := server.New(cfg)
	go func() {
		if err := srv.Start(); err != nil {
			logger.Log.ErrorContext(context.Background(), "server error", "error", err)
			os.Exit(1)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.InfoContext(context.Background(), "shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.ErrorContext(context.Background(), "shutdown error", "error", err)
	}
}
