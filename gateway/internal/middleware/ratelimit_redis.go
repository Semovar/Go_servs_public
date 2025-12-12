package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// RedisRateLimiter implements rate limiting using Redis sliding window log algorithm
type RedisRateLimiter struct {
	client  *redis.Client
	logger  *zap.Logger
	requests int
	window   time.Duration
}

// NewRedisRateLimiter creates a new Redis-based rate limiter
func NewRedisRateLimiter(client *redis.Client, requests int, window time.Duration, logger *zap.Logger) *RedisRateLimiter {
	return &RedisRateLimiter{
		client:   client,
		logger:   logger,
		requests: requests,
		window:   window,
	}
}

// Middleware returns a Gin middleware function for rate limiting
func (rl *RedisRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use tenant_id as key for rate limiting
		key := GetTenantID(c)
		if key == "" {
			key = c.ClientIP() // Fallback to IP if no tenant
		}

		// Create context with timeout for Redis operations (fail fast)
		ctx := c.Request.Context()
		redisCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		redisKey := fmt.Sprintf("rate_limit:%s", key)

		// Use Redis sliding window log algorithm
		now := time.Now().Unix()
		windowStart := now - int64(rl.window.Seconds())

		// Remove old entries outside the window
		err := rl.client.ZRemRangeByScore(redisCtx, redisKey, "0", fmt.Sprintf("%d", windowStart)).Err()
		if err != nil {
			rl.logger.Error("Redis rate limit error (removing old entries)", 
				zap.Error(err),
				zap.String("key", redisKey),
			)
			// On error, allow request (fail open)
			c.Next()
			return
		}

		// Count current requests in window
		count, err := rl.client.ZCard(redisCtx, redisKey).Result()
		if err != nil {
			rl.logger.Error("Redis rate limit error (counting requests)", 
				zap.Error(err),
				zap.String("key", redisKey),
			)
			// On error, allow request (fail open)
			c.Next()
			return
		}

		if count >= int64(rl.requests) {
			c.JSON(429, gin.H{
				"error": "rate limit exceeded",
				"retry_after": int(rl.window.Seconds()),
			})
			c.Abort()
			return
		}

		// Add current request to the sorted set
		member := fmt.Sprintf("%d-%d", now, time.Now().UnixNano())
		err = rl.client.ZAdd(redisCtx, redisKey, redis.Z{
			Score:  float64(now),
			Member: member,
		}).Err()
		if err != nil {
			rl.logger.Error("Redis rate limit error (adding request)", 
				zap.Error(err),
				zap.String("key", redisKey),
			)
			// On error, allow request (fail open)
			c.Next()
			return
		}

		// Set expiry on the key (cleanup)
		err = rl.client.Expire(redisCtx, redisKey, rl.window).Err()
		if err != nil {
			rl.logger.Warn("Redis rate limit warning (setting expiry)", 
				zap.Error(err),
				zap.String("key", redisKey),
			)
			// Non-critical error, continue
		}

		c.Next()
	}
}

