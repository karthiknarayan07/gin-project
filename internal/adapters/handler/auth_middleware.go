package handler

import (
	"net/http"
	"strings"

	"gin-project/internal/core/ports"
	"gin-project/pkg/response"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey = "userID"
	ContextRolesKey  = "roles"
)

func AuthMiddleware(tokenService ports.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "Authorization header required")
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, http.StatusUnauthorized, "Invalid authorization header format")
			c.Abort()
			return
		}

		tokenString := parts[1]
		user, err := tokenService.ValidateToken(tokenString)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, user.ID)
		// Store roles for RBAC
		var roles []string
		for _, r := range user.Roles {
			roles = append(roles, r.Name)
		}
		c.Set(ContextRolesKey, roles)

		c.Next()
	}
}

// RBACMiddleware checks if the user has at least one of the required roles
// Note: In a real ABAC system, we would check Permissions, not just Roles.
// But for this requirement "Create RBAC Roles... like Storage Reader", checking Roles is the first step.
// To support "Permission" based checks (better), we should map Roles to Permissions and check Permissions.
// The TokenService returns a User with Roles. If we want to check Permissions, we need to load them or include them in the token.
// The current JWT implementation includes Roles in claims.
// Let's assume for now we check Roles directly as requested ("Create RBAC Roles...").
// But the plan said "RBACMiddleware: Checks if user has required permission/role".
// Let's implement a Permission-based check if possible, or Role-based if easier given current state.
// The User struct from ValidateToken has Roles. The Roles have Names.
// If we want to check Permissions, we'd need to fetch them.
// Let's stick to Role-based check for the middleware as per "Create RBAC Roles" request, but allow checking for specific permissions if we expand.
func RBACMiddleware(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRolesInterface, exists := c.Get(ContextRolesKey)
		if !exists {
			response.Error(c, http.StatusForbidden, "No roles found")
			c.Abort()
			return
		}

		userRoles := userRolesInterface.([]string)
		hasRole := false
		for _, userRole := range userRoles {
			// Super Admin bypass
			if userRole == "Admin" {
				hasRole = true
				break
			}
			for _, required := range requiredRoles {
				if userRole == required {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			response.Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}
