package events

import (
	"context"
	"core/internal/models"
	"core/internal/repository"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// DLQService управляет Dead Letter Queue
type DLQService struct {
	repo   repository.DLQRepository
	logger *zap.Logger
}

// NewDLQService создает новый DLQ сервис
func NewDLQService(repo repository.DLQRepository, logger *zap.Logger) *DLQService {
	return &DLQService{
		repo:   repo,
		logger: logger,
	}
}

// AddToDLQ добавляет событие в DLQ
func (s *DLQService) AddToDLQ(
	ctx context.Context,
	originalEventID uuid.UUID,
	topic string,
	payload map[string]interface{},
	errorMessage string,
	tenantID *uuid.UUID,
) error {
	dlqEvent := &models.DLQEvent{
		ID:            uuid.New(),
		OriginalEventID: originalEventID,
		Topic:         topic,
		Payload:       payload,
		ErrorMessage:  errorMessage,
		RetryCount:    0,
		MaxRetries:    5,
		CreatedAt:     time.Now(),
		TenantID:      tenantID,
	}

	if err := s.repo.Add(ctx, dlqEvent); err != nil {
		return fmt.Errorf("failed to add event to DLQ: %w", err)
	}

	s.logger.Warn("event added to DLQ",
		zap.String("original_event_id", originalEventID.String()),
		zap.String("topic", topic),
		zap.String("error", errorMessage),
	)

	return nil
}

// ShouldRetry проверяет, нужно ли повторять обработку
func (s *DLQService) ShouldRetry(retryCount, maxRetries int) bool {
	return retryCount < maxRetries
}

// GetRetryDelay вычисляет задержку для retry (exponential backoff)
func (s *DLQService) GetRetryDelay(retryCount int) time.Duration {
	// Exponential backoff: 1s, 2s, 4s, 8s, 16s
	delay := time.Duration(1<<uint(retryCount)) * time.Second
	if delay > 30*time.Second {
		delay = 30 * time.Second // Максимум 30 секунд
	}
	return delay
}

