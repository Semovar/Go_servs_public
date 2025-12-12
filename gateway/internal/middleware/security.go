package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityHeaders добавляет заголовки безопасности к ответам
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// X-Content-Type-Options: предотвращает MIME-sniffing
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		
		// X-Frame-Options: предотвращает clickjacking
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		
		// X-XSS-Protection: включение XSS фильтра (устаревший, но все еще используется)
		c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")
		
		// Referrer-Policy: контроль передачи referrer информации
		c.Writer.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// Permissions-Policy: контроль доступа к API браузера
		c.Writer.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		
		// Content-Security-Policy: политика безопасности контента
		// Для API endpoints не устанавливаем строгий CSP, так как это может блокировать запросы
		// CSP в основном нужен для HTML страниц, а не для API
		// Если нужно, можно установить более мягкий CSP только для API
		if !isAPIRequest(c.Request.URL.Path) {
			c.Writer.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'")
		}
		
		c.Next()
	}
}

// isAPIRequest проверяет, является ли запрос API запросом
func isAPIRequest(path string) bool {
	return len(path) >= 4 && path[:4] == "/api"
}

