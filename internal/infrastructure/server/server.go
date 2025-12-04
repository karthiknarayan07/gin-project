package server

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-project/internal/adapters/handler"
	"gin-project/internal/infrastructure/config"
	"gin-project/internal/infrastructure/logger"
	"gin-project/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Server struct {
	router *gin.Engine
	config *config.Config
	db     *gorm.DB
}

func NewServer(cfg *config.Config, db *gorm.DB) *Server {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery()) // Use custom recovery if needed, or default
	router.Use(handler.ErrorHandler())
	router.Use(handler.RecoveryMiddleware())

	// Basic Health Check
	router.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{"status": "up"}, "Server is healthy")
	})

	return &Server{
		router: router,
		config: cfg,
		db:     db,
	}
}

func (s *Server) Run() {
	srv := &http.Server{
		Addr:    ":" + s.config.Server.Port,
		Handler: s.router,
	}

	// Graceful Shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("listen: %s\n", zap.Error(err))
		}
	}()

	logger.Log.Info("Server started", zap.String("port", s.config.Server.Port))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown:", zap.Error(err))
	}

	logger.Log.Info("Server exiting")
}
