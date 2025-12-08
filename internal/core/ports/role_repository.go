package ports

import "gin-project/internal/core/domain"

type RoleRepository interface {
	GetByName(name string) (*domain.Role, error)
	GetByNames(names []string) ([]domain.Role, error)
}
