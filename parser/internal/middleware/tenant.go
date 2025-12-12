package middleware

import (
	"github.com/gin-gonic/gin"
)

// GetTenantID извлекает tenant ID из заголовка
func GetTenantID(c *gin.Context) string {
	return c.GetHeader("X-Tenant-ID")
}

