package services

import (
	"gin-project/internal/adapters/repository"
	"gin-project/internal/core/domain"
)

type SalesService struct {
	repo *repository.PostgresSalesRepository
}

func NewSalesService(repo *repository.PostgresSalesRepository) *SalesService {
	return &SalesService{repo: repo}
}

func (s *SalesService) CreateSale(product string, amount float64, userID uint) (*domain.Sale, error) {
	sale := &domain.Sale{
		Product:   product,
		Amount:    amount,
		CreatedBy: userID,
	}
	if err := s.repo.Create(sale); err != nil {
		return nil, err
	}
	return sale, nil
}

func (s *SalesService) GetAllSales() ([]domain.Sale, error) {
	return s.repo.GetAll()
}
