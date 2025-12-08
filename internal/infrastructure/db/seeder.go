package db

import (
	"gin-project/internal/core/domain"
	"gin-project/internal/infrastructure/logger"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedRolesAndAdmin(db *gorm.DB) {
	// 1. Roles
	roles := []string{
		"Admin",
		"Sales Reader", "Sales Contributor", "Sales Owner",
		"Purchase Reader", "Purchase Contributor", "Purchase Owner",
	}

	for _, roleName := range roles {
		var role domain.Role
		if err := db.FirstOrCreate(&role, domain.Role{Name: roleName}).Error; err != nil {
			logger.Log.Error("Failed to seed role", zap.String("role", roleName), zap.Error(err))
		}
	}

	// 2. Admin User
	var adminRole domain.Role
	if err := db.Where("name = ?", "Admin").First(&adminRole).Error; err != nil {
		logger.Log.Error("Failed to find Admin role for seeding")
		return
	}

	var adminUser domain.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create Admin
			hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
			adminUser = domain.User{
				Name:     "Super Admin",
				Email:    "admin@example.com",
				Password: string(hashedPassword),
				IsActive: true,
				Roles:    []domain.Role{adminRole},
			}
			if err := db.Create(&adminUser).Error; err != nil {
				logger.Log.Error("Failed to create admin user", zap.Error(err))
			} else {
				logger.Log.Info("Seeded Admin user")
			}
		} else {
			logger.Log.Error("Failed to check admin user existence", zap.Error(err))
		}
	}
}
