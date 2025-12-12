package middleware

import (
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

// RateLimiter implements a simple in-memory rate limiter using token bucket algorithm
type RateLimiter struct {
	requests map[string]*bucket
	mu       sync.RWMutex
	limit    int           // Maximum requests
	window   time.Duration // Time window
	cleanup  *time.Ticker
	logger   *zap.Logger
}

type bucket struct {
	tokens     int
	lastRefill time.Time
	mu         sync.Mutex
}

// NewRateLimiter creates a new rate limiter
// limit: maximum number of requests
// window: time window for the limit (e.g., 1 minute)
func NewRateLimiter(limit int, window time.Duration, logger *zap.Logger) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string]*bucket),
		limit:    limit,
		window:   window,
		logger:   logger,
	}

	// Cleanup old entries every 5 minutes
	rl.cleanup = time.NewTicker(5 * time.Minute)
	go rl.cleanupOldEntries()

	return rl
}

// Allow checks if a request from the given key should be allowed
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.RLock()
	b, exists := rl.requests[key]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		// Double-check after acquiring write lock
		b, exists = rl.requests[key]
		if !exists {
			b = &bucket{
				tokens:     rl.limit - 1,
				lastRefill: time.Now(),
			}
			rl.requests[key] = b
		}
		rl.mu.Unlock()
		return true
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	// Refill tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(b.lastRefill)
	if elapsed >= rl.window {
		// Reset bucket
		b.tokens = rl.limit - 1
		b.lastRefill = now
		return true
	}

	// Check if we have tokens
	if b.tokens > 0 {
		b.tokens--
		return true
	}

	return false
}

// cleanupOldEntries removes entries that haven't been used in the last hour
func (rl *RateLimiter) cleanupOldEntries() {
	for range rl.cleanup.C {
		rl.mu.Lock()
		now := time.Now()
		for key, b := range rl.requests {
			b.mu.Lock()
			if now.Sub(b.lastRefill) > time.Hour {
				delete(rl.requests, key)
			}
			b.mu.Unlock()
		}
		rl.mu.Unlock()
	}
}

// RateLimitMiddleware creates a middleware that rate limits requests by IP address
func RateLimitMiddleware(limit int, window time.Duration, logger *zap.Logger) func(http.Handler) http.Handler {
	limiter := NewRateLimiter(limit, window, logger)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get client IP
			ip := getClientIP(r)

			if !limiter.Allow(ip) {
				logger.Warn("rate limit exceeded",
					zap.String("ip", ip),
					zap.String("path", r.URL.Path),
					zap.String("method", r.Method),
				)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"too many requests","message":"rate limit exceeded"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fallback to RemoteAddr
	ip := r.RemoteAddr
	// Remove port if present
	if idx := len(ip) - 1; idx >= 0 && ip[idx] == ']' {
		// IPv6 address
		return ip
	}
	if idx := len(ip) - 1; idx >= 0 && ip[idx] >= '0' && ip[idx] <= '9' {
		// Has port, remove it
		for i := len(ip) - 1; i >= 0; i-- {
			if ip[i] == ':' {
				return ip[:i]
			}
		}
	}
	return ip
}

