package main

import (
	"gin-project/internal/core/domain"
	"gin-project/internal/infrastructure/config"
	"gin-project/internal/infrastructure/db"
	"gin-project/internal/infrastructure/logger"
	"gin-project/internal/infrastructure/server"
	"gin-project/internal/infrastructure/storage"

	"go.uber.org/zap"
)

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	// 2. Init Logger
	logger.InitLogger(cfg.Logger, cfg.Server.Mode)
	defer logger.Log.Sync()

	// 3. Init Database
	database, err := db.NewDatabase(cfg.Database)
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Init Storage (Optional, just to verify factory)
	if cfg.Storage.Type != "" {
		_, err := storage.NewObjectStorage(cfg.Storage)
		if err != nil {
			logger.Log.Fatal("Failed to initialize storage", zap.Error(err))
		}
		logger.Log.Info("Storage initialized", zap.String("type", cfg.Storage.Type))
	}

	// Auto Migrate (For demonstration, be careful in production)
	if err := database.AutoMigrate(&domain.User{}, &domain.Role{}, &domain.Permission{}, &domain.Sale{}, &domain.Purchase{}); err != nil {
		logger.Log.Fatal("Failed to migrate database", zap.Error(err))
	}

	// Seed Data
	db.SeedRolesAndAdmin(database)

	// 4. Init Server
	srv := server.NewServer(cfg, database)

	// 5. Run Server
	srv.Run()
}
