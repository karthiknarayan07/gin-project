package server

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-project/internal/adapters/handler"
	"gin-project/internal/adapters/repository"
	"gin-project/internal/core/services"
	"gin-project/internal/infrastructure/auth"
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

	// Dependencies
	tokenService := auth.NewJWTService(cfg)
	userRepo := repository.NewPostgresUserRepository(db)
	roleRepo := repository.NewPostgresRoleRepository(db)
	authService := services.NewAuthService(userRepo, roleRepo, tokenService)
	authHandler := handler.NewAuthHandler(authService)

	// Public Routes
	api := router.Group("/api")
	{
		api.POST("/login", authHandler.Login)
		// Register is protected by Admin role usually, but for initial setup we might leave it open or seed admin.
		// The requirement says "registering user by admin". So this endpoint should be protected.
	}

	// Sales & Purchase Dependencies
	salesRepo := repository.NewPostgresSalesRepository(db)
	salesService := services.NewSalesService(salesRepo)
	salesHandler := handler.NewSalesHandler(salesService)

	purchaseRepo := repository.NewPostgresPurchaseRepository(db)
	purchaseService := services.NewPurchaseService(purchaseRepo)
	purchaseHandler := handler.NewPurchaseHandler(purchaseService)

	// Protected Routes
	protected := api.Group("/")
	protected.Use(handler.AuthMiddleware(tokenService))
	{
		// Admin only registration
		protected.POST("/register", handler.RBACMiddleware("Admin"), authHandler.Register)

		protected.GET("/me", func(c *gin.Context) {
			userID, _ := c.Get(handler.ContextUserIDKey)
			response.Success(c, gin.H{"user_id": userID}, "User profile")
		})

		// Sales Routes
		sales := protected.Group("/sales")
		{
			sales.GET("/", handler.RBACMiddleware("Sales Reader", "Sales Contributor", "Sales Owner"), salesHandler.GetAllSales)
			sales.POST("/", handler.RBACMiddleware("Sales Contributor", "Sales Owner"), salesHandler.CreateSale)
		}

		// Purchase Routes
		purchases := protected.Group("/purchases")
		{
			purchases.GET("/", handler.RBACMiddleware("Purchase Reader", "Purchase Contributor", "Purchase Owner"), purchaseHandler.GetAllPurchases)
			purchases.POST("/", handler.RBACMiddleware("Purchase Contributor", "Purchase Owner"), purchaseHandler.CreatePurchase)
		}
	}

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
