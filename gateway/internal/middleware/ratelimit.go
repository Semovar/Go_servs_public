package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// InMemoryRateLimiter implements rate limiting using in-memory token bucket
// This is a fallback when Redis is not available (for development/testing)
type InMemoryRateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	requests int
	window   time.Duration
}

// NewInMemoryRateLimiter creates a new in-memory rate limiter
// Note: This is not suitable for production with multiple instances
func NewInMemoryRateLimiter(requests int, window time.Duration) *InMemoryRateLimiter {
	return &InMemoryRateLimiter{
		limiters: make(map[string]*rate.Limiter),
		requests: requests,
		window:   window,
	}
}

func (rl *InMemoryRateLimiter) getLimiter(key string) *rate.Limiter {
	rl.mu.RLock()
	limiter, exists := rl.limiters[key]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		// Double check
		limiter, exists = rl.limiters[key]
		if !exists {
			// Create new limiter: requests per window
			limiter = rate.NewLimiter(rate.Every(rl.window/time.Duration(rl.requests)), rl.requests)
			rl.limiters[key] = limiter
		}
		rl.mu.Unlock()
	}

	return limiter
}

func (rl *InMemoryRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use tenant_id as key for rate limiting
		key := GetTenantID(c)
		if key == "" {
			key = c.ClientIP() // Fallback to IP if no tenant
		}

		limiter := rl.getLimiter(key)
		if !limiter.Allow() {
			c.JSON(429, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// Deprecated: Use RedisRateLimiter for production. This is kept for backwards compatibility.
func NewRateLimiter(requests int, window time.Duration) *InMemoryRateLimiter {
	return NewInMemoryRateLimiter(requests, window)
}

