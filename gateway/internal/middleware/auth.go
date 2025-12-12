package middleware

import (
	"context"
	"net/http"
	"strings"

	"gateway/internal/auth"
	"gateway/internal/config"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	TenantIDKey = "tenant_id"
	UserIDKey   = "user_id"
	RolesKey    = "roles"
)

type AuthMiddleware struct {
	verifier *auth.JWTVerifier
	logger   *zap.Logger
}

func NewAuthMiddleware(cfg config.AuthConfig, logger *zap.Logger) (*AuthMiddleware, error) {
	verifier, err := auth.NewJWTVerifier(cfg.JWTPublicKeyPath, cfg.JWTIssuer, cfg.JWTAudience)
	if err != nil {
		return nil, err
	}

	return &AuthMiddleware{
		verifier: verifier,
		logger:   logger,
	}, nil
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for X-Tenant-ID header (for testing)
		if tenantID := c.GetHeader("X-Tenant-ID"); tenantID != "" {
			c.Set(TenantIDKey, tenantID)
			c.Set(UserIDKey, "test-user")
			c.Set(RolesKey, []string{"user"})
			c.Next()
			return
		}

		// Extract token: try Authorization header, then access_token cookie
		tokenString := ""
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "invalid authorization header format",
				})
				c.Abort()
				return
			}
		} else {
			if cookieToken, err := c.Cookie("access_token"); err == nil && cookieToken != "" {
				tokenString = cookieToken
			}
		}

		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization token",
			})
			c.Abort()
			return
		}

		// Verify token
		claims, err := m.verifier.VerifyToken(tokenString)
		if err != nil {
			m.logger.Warn("Failed to verify token", zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})
			c.Abort()
			return
		}

		// Set context values
		c.Set(TenantIDKey, claims.TenantID)
		c.Set(UserIDKey, claims.UserID)
		c.Set(RolesKey, claims.Roles)

		// Add to request context
		ctx := context.WithValue(c.Request.Context(), TenantIDKey, claims.TenantID)
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, RolesKey, claims.Roles)
		c.Request = c.Request.WithContext(ctx)
		
		// Также передаем роли в заголовке для Core Service
		if len(claims.Roles) > 0 {
			rolesHeader := strings.Join(claims.Roles, ",")
			c.Request.Header.Set("X-User-Roles", rolesHeader)
		}

		c.Next()
	}
}

func GetTenantID(c *gin.Context) string {
	if tenantID, exists := c.Get(TenantIDKey); exists {
		if id, ok := tenantID.(string); ok {
			return id
		}
	}
	return ""
}

func GetUserID(c *gin.Context) string {
	if userID, exists := c.Get(UserIDKey); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}

func GetRoles(c *gin.Context) []string {
	if roles, exists := c.Get(RolesKey); exists {
		if r, ok := roles.([]string); ok {
			return r
		}
	}
	return []string{}
}

