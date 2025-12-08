package auth

import (
	"errors"
	"fmt"
	"time"

	"gin-project/internal/core/domain"
	"gin-project/internal/core/ports"
	"gin-project/internal/infrastructure/config"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secretKey []byte
	issuer    string
}

type CustomClaims struct {
	UserID uint     `json:"user_id"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

func NewJWTService(cfg *config.Config) ports.TokenService {
	// In a real app, secret should be from config/env
	// For now, using a hardcoded fallback or config if available
	// Assuming we add JWTSecret to config later, for now using a default
	secret := "super-secret-key-change-me"
	return &JWTService{
		secretKey: []byte(secret),
		issuer:    "gin-project",
	}
}

func (s *JWTService) GenerateToken(user *domain.User) (string, error) {
	roles := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roles[i] = role.Name
	}

	claims := CustomClaims{
		UserID: user.ID,
		Email:  user.Email,
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secretKey)
}

func (s *JWTService) ValidateToken(tokenString string) (*domain.User, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		// Return a partial user object with data from claims
		// In a real app, you might want to fetch fresh data from DB if critical,
		// but for stateless auth, claims are usually enough.
		// We need to reconstruct roles
		var roles []domain.Role
		for _, r := range claims.Roles {
			roles = append(roles, domain.Role{Name: r})
		}

		return &domain.User{
			ID:    claims.UserID,
			Email: claims.Email,
			Roles: roles,
		}, nil
	}

	return nil, errors.New("invalid token")
}
