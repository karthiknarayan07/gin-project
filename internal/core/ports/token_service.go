package ports

import "gin-project/internal/core/domain"

type TokenService interface {
	GenerateToken(user *domain.User) (string, error)
	ValidateToken(tokenString string) (*domain.User, error)
}
