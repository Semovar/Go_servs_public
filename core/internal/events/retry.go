package events

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// RetryConfig конфигурация для retry механизма
type RetryConfig struct {
	MaxRetries      int
	InitialDelay    time.Duration
	MaxDelay        time.Duration
	BackoffMultiplier float64
}

// DefaultRetryConfig возвращает конфигурацию по умолчанию
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:       5,
		InitialDelay:     1 * time.Second,
		MaxDelay:         30 * time.Second,
		BackoffMultiplier: 2.0,
	}
}

// RetryHandler выполняет функцию с retry механизмом
func RetryHandler(
	ctx context.Context,
	fn func() error,
	config RetryConfig,
	logger *zap.Logger,
) error {
	var lastErr error
	
	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := calculateBackoff(attempt, config)
			logger.Info("retrying operation",
				zap.Int("attempt", attempt),
				zap.Duration("delay", delay),
			)
			
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		
		err := fn()
		if err == nil {
			if attempt > 0 {
				logger.Info("operation succeeded after retry",
					zap.Int("attempt", attempt),
				)
			}
			return nil
		}
		
		lastErr = err
		logger.Warn("operation failed",
			zap.Int("attempt", attempt),
			zap.Error(err),
		)
	}
	
	return fmt.Errorf("operation failed after %d attempts: %w", config.MaxRetries+1, lastErr)
}

// calculateBackoff вычисляет задержку для exponential backoff
func calculateBackoff(attempt int, config RetryConfig) time.Duration {
	delay := time.Duration(float64(config.InitialDelay) * pow(config.BackoffMultiplier, float64(attempt-1)))
	if delay > config.MaxDelay {
		delay = config.MaxDelay
	}
	return delay
}

func pow(base, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}

