package repository

import (
	"gin-project/internal/core/domain"
	"gin-project/internal/core/ports"

	"gorm.io/gorm"
)

type PostgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) ports.UserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

func (r *PostgresUserRepository) GetByID(id uint) (*domain.User, error) {
	var user domain.User
	if err := r.db.Preload("Roles.Permissions").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetByEmail(email string) (*domain.User, error) {
	var user domain.User
	if err := r.db.Preload("Roles.Permissions").Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) Update(user *domain.User) error {
	return r.db.Save(user).Error
}

func (r *PostgresUserRepository) Delete(id uint) error {
	return r.db.Delete(&domain.User{}, id).Error
}
