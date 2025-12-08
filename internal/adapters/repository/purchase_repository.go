package repository

import (
	"gin-project/internal/core/domain"

	"gorm.io/gorm"
)

type PostgresPurchaseRepository struct {
	db *gorm.DB
}

func NewPostgresPurchaseRepository(db *gorm.DB) *PostgresPurchaseRepository {
	return &PostgresPurchaseRepository{db: db}
}

func (r *PostgresPurchaseRepository) Create(purchase *domain.Purchase) error {
	return r.db.Create(purchase).Error
}

func (r *PostgresPurchaseRepository) GetAll() ([]domain.Purchase, error) {
	var purchases []domain.Purchase
	if err := r.db.Find(&purchases).Error; err != nil {
		return nil, err
	}
	return purchases, nil
}

func (r *PostgresPurchaseRepository) GetByID(id uint) (*domain.Purchase, error) {
	var purchase domain.Purchase
	if err := r.db.First(&purchase, id).Error; err != nil {
		return nil, err
	}
	return &purchase, nil
}
