package repository

import (
	"gin-project/internal/core/domain"

	"gorm.io/gorm"
)

type PostgresSalesRepository struct {
	db *gorm.DB
}

func NewPostgresSalesRepository(db *gorm.DB) *PostgresSalesRepository {
	return &PostgresSalesRepository{db: db}
}

func (r *PostgresSalesRepository) Create(sale *domain.Sale) error {
	return r.db.Create(sale).Error
}

func (r *PostgresSalesRepository) GetAll() ([]domain.Sale, error) {
	var sales []domain.Sale
	if err := r.db.Find(&sales).Error; err != nil {
		return nil, err
	}
	return sales, nil
}

func (r *PostgresSalesRepository) GetByID(id uint) (*domain.Sale, error) {
	var sale domain.Sale
	if err := r.db.First(&sale, id).Error; err != nil {
		return nil, err
	}
	return &sale, nil
}
