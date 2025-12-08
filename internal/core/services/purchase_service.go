package services

import (
	"gin-project/internal/adapters/repository"
	"gin-project/internal/core/domain"
)

type PurchaseService struct {
	repo *repository.PostgresPurchaseRepository
}

func NewPurchaseService(repo *repository.PostgresPurchaseRepository) *PurchaseService {
	return &PurchaseService{repo: repo}
}

func (s *PurchaseService) CreatePurchase(vendor string, amount float64, userID uint) (*domain.Purchase, error) {
	purchase := &domain.Purchase{
		Vendor:    vendor,
		Amount:    amount,
		CreatedBy: userID,
	}
	if err := s.repo.Create(purchase); err != nil {
		return nil, err
	}
	return purchase, nil
}

func (s *PurchaseService) GetAllPurchases() ([]domain.Purchase, error) {
	return s.repo.GetAll()
}
