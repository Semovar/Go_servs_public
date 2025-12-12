package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	// Разрешенные origins (для production укажите конкретные домены)
	allowedOrigins := []string{
		"http://localhost:3000",
		"http://localhost:3001",
		"http://localhost:3002",
	}
	
	// В development режиме разрешаем все origins (для VPN и локальной разработки)
	// В production это должно быть отключено через переменную окружения
	allowAllOrigins := os.Getenv("CORS_ALLOW_ALL") == "true" || os.Getenv("ENV") == "development"
	
	// Если CORS_ORIGINS установлен, использовать его (разделенный запятой)
	if corsEnv := os.Getenv("CORS_ORIGINS"); corsEnv != "" && corsEnv != "*" {
		allowedOrigins = strings.Split(corsEnv, ",")
		for i := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(allowedOrigins[i])
		}
		// Добавляем также варианты с/без trailing slash и с/без www
		additionalOrigins := []string{}
		for _, origin := range allowedOrigins {
			// Если origin содержит домен, добавляем варианты
			if strings.Contains(origin, "://") {
				// Добавляем вариант без trailing slash (если был)
				if strings.HasSuffix(origin, "/") {
					additionalOrigins = append(additionalOrigins, strings.TrimSuffix(origin, "/"))
				}
				// Добавляем вариант с trailing slash (если не было)
				if !strings.HasSuffix(origin, "/") {
					additionalOrigins = append(additionalOrigins, origin+"/")
				}
			}
		}
		allowedOrigins = append(allowedOrigins, additionalOrigins...)
	}
	
	allowedOriginsMap := make(map[string]bool)
	for _, origin := range allowedOrigins {
		allowedOriginsMap[origin] = true
	}
	
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		
		// Если запрос идет с того же домена (same-origin), CORS не нужен
		// Но мы все равно устанавливаем заголовки для совместимости
		// Если Origin пустой или совпадает с Host, это same-origin запрос
		host := c.GetHeader("Host")
		isSameOrigin := origin == "" || (origin != "" && strings.Contains(origin, host))
		
		// Always set CORS headers for preflight requests
		// Handle preflight requests first
		if c.Request.Method == "OPTIONS" {
			// Для same-origin запросов всегда разрешаем
			if isSameOrigin && origin != "" {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			} else if origin != "" {
				// Проверяем origin против белого списка
				if allowedOriginsMap[origin] {
					c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
					c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
				} else if allowedOriginsMap["*"] {
					c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
				} else if allowAllOrigins {
					// В development режиме разрешаем любой origin
					c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
					c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
				} else {
					// Если origin не в списке и не development, не устанавливаем заголовки
					// Это вызовет CORS ошибку в браузере
				}
			}
			
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Tenant-ID, X-User-ID, X-Request-ID, traceparent")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
			c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")
			c.Writer.Header().Set("Access-Control-Max-Age", "86400") // 24 hours
			
			c.Writer.WriteHeader(http.StatusNoContent)
			c.Abort()
			return
		}
		
		// For actual requests, set CORS headers if origin is present
		// Для same-origin запросов всегда разрешаем
		if isSameOrigin && origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		} else if origin != "" {
			// Проверяем origin против белого списка
			if allowedOriginsMap[origin] {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			} else if allowedOriginsMap["*"] {
				// Если разрешен "*", не устанавливаем credentials (небезопасно)
				c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
				// НЕ устанавливаем Access-Control-Allow-Credentials при "*"
			} else if allowAllOrigins {
				// В development режиме разрешаем любой origin (для VPN и локальной разработки)
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			} else {
				// В production для неразрешенных origins не устанавливаем заголовки
				// Это вызовет CORS ошибку в браузере, что правильно для безопасности
			}
		}
		
		// Always set these headers for all requests
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Tenant-ID, X-User-ID, X-Request-ID, traceparent")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400") // 24 hours

		c.Next()
	}
}

