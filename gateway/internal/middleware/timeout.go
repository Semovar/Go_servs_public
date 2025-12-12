package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestTimeout adds a timeout to the request context
// This ensures that all downstream operations (Core, Parser, Redis) respect the timeout
func RequestTimeout(timeout time.Duration, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create context with timeout from request context
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		// Replace request context with timeout context
		c.Request = c.Request.WithContext(ctx)

		// Continue processing
		c.Next()

		// Check if context was cancelled due to timeout
		if ctx.Err() == context.DeadlineExceeded {
			logger.Warn("Request timeout exceeded",
				zap.String("path", c.Request.URL.Path),
				zap.String("method", c.Request.Method),
				zap.Duration("timeout", timeout),
			)
			// Response may have already been sent, but we log it anyway
		}
	}
}

