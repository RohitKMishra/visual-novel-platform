package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"visual-novel-platform/backend/internal/config"
	"visual-novel-platform/backend/pkg/logger"
)

type Server struct {
	engine *gin.Engine
	cfg    *config.Config
	http   *http.Server
}

func New(cfg *config.Config) *Server {
	gin.SetMode(ginMode(cfg.Env))
	engine := gin.Default()
	engine.GET("/health", healthHandler)
	return &Server{engine: engine, cfg: cfg}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.Port)
	s.http = &http.Server{
		Addr:         addr,
		Handler:      s.engine,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	logger.Log.InfoContext(context.Background(), "starting server", "addr", addr)
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func ginMode(env string) string {
	if env == "production" {
		return gin.ReleaseMode
	}
	return gin.DebugMode
}
