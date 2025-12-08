package services

import (
	"errors"

	"gin-project/internal/core/domain"
	"gin-project/internal/core/ports"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo     ports.UserRepository
	roleRepo     ports.RoleRepository
	tokenService ports.TokenService
}

func NewAuthService(userRepo ports.UserRepository, roleRepo ports.RoleRepository, tokenService ports.TokenService) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		roleRepo:     roleRepo,
		tokenService: tokenService,
	}
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	return s.tokenService.GenerateToken(user)
}

func (s *AuthService) Register(user *domain.User, roleNames []string) error {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)

	// Fetch Roles
	if len(roleNames) > 0 {
		roles, err := s.roleRepo.GetByNames(roleNames)
		if err != nil {
			return err
		}
		user.Roles = roles
	}

	return s.userRepo.Create(user)
}
