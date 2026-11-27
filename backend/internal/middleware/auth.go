package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tibeb/backend/internal/auth"
	"github.com/tibeb/backend/internal/config"
	"github.com/tibeb/backend/internal/models"
	"gorm.io/gorm"
)

const (
	ContextUserKey  = "auth_user"
	ContextRolesKey = "auth_roles"
)

func ResolveUserRoles(cfg *config.Config, user *models.User) []string {
	roleSet := map[string]bool{
		models.RoleReader: true, // Everyone always has reader capabilities
	}
	for _, r := range user.Roles {
		if r.Role != "" {
			roleSet[r.Role] = true
		}
	}
	if cfg.IsAdminUsername(user.Username) {
		roleSet[models.RoleAdmin] = true
	}

	order := []string{models.RoleReader, models.RoleWriter, models.RoleCurator, models.RoleAdmin}
	out := make([]string, 0, len(roleSet))
	for _, r := range order {
		if roleSet[r] {
			out = append(out, r)
		}
	}
	return out
}

func extractAccessToken(c *gin.Context) string {
	if header := c.GetHeader("Authorization"); strings.HasPrefix(header, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	}
	if cookie, err := c.Cookie("tibeb_access"); err == nil && cookie != "" {
		return cookie
	}
	return ""
}

func OptionalAuth(db *gorm.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractAccessToken(c)
		if token == "" {
			c.Next()
			return
		}
		claims, err := auth.ParseAccessToken(cfg.JWTSecret, token)
		if err != nil {
			c.Next()
			return
		}
		uid, err := uuid.Parse(claims.UserID)
		if err != nil {
			c.Next()
			return
		}
		var user models.User
		if err := db.Preload("Roles").First(&user, "id = ?", uid).Error; err != nil {
			c.Next()
			return
		}
		if user.IsSuspended && !cfg.IsAdminUsername(user.Username) {
			c.Next()
			return
		}
		roles := ResolveUserRoles(cfg, &user)
		c.Set(ContextUserKey, &user)
		c.Set(ContextRolesKey, roles)
		c.Next()
	}
}

func RequireAuth(db *gorm.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractAccessToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		claims, err := auth.ParseAccessToken(cfg.JWTSecret, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired session"})
			return
		}
		uid, err := uuid.Parse(claims.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user token"})
			return
		}
		var user models.User
		if err := db.Preload("Roles").First(&user, "id = ?", uid).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}
		if user.IsSuspended && !cfg.IsAdminUsername(user.Username) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "account suspended"})
			return
		}
		roles := ResolveUserRoles(cfg, &user)
		c.Set(ContextUserKey, &user)
		c.Set(ContextRolesKey, roles)
		c.Next()
	}
}

func RequireAnyRole(allowed ...string) gin.HandlerFunc {
	allowedSet := make(map[string]bool, len(allowed)+1)
	for _, r := range allowed {
		allowedSet[r] = true
	}
	allowedSet[models.RoleAdmin] = true

	return func(c *gin.Context) {
		roles := GetRoles(c)
		for _, r := range roles {
			if allowedSet[r] {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error":          "you do not have the required role for this action",
			"required_roles": allowed,
		})
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasRole(c, models.RoleAdmin) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "admin privileges required"})
			return
		}
		c.Next()
	}
}

func GetUser(c *gin.Context) *models.User {
	v, ok := c.Get(ContextUserKey)
	if !ok {
		return nil
	}
	u, _ := v.(*models.User)
	return u
}

func GetRoles(c *gin.Context) []string {
	v, ok := c.Get(ContextRolesKey)
	if !ok {
		return nil
	}
	r, _ := v.([]string)
	return r
}

func HasRole(c *gin.Context, role string) bool {
	for _, r := range GetRoles(c) {
		if r == role || r == models.RoleAdmin {
			return true
		}
	}
	return false
}
