package storage

import (
	"errors"
	"fmt"

	"gin-project/internal/core/ports"
	"gin-project/internal/infrastructure/config"
)

func NewObjectStorage(cfg config.StorageConfig) (ports.ObjectStorage, error) {
	switch cfg.Type {
	case "s3":
		return NewS3Storage(cfg)
	case "azure":
		return NewAzureStorage(cfg)
	case "":
		// Default or No-op, or error if mandatory
		return nil, errors.New("storage type not specified")
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", cfg.Type)
	}
}
