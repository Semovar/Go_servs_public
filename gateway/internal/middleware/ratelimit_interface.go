package middleware

import "github.com/gin-gonic/gin"

// RateLimiterInterface defines the interface for rate limiting middleware
type RateLimiterInterface interface {
	Middleware() gin.HandlerFunc
}

