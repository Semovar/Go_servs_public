package events

import (
	"context"
	"core/internal/repository"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// IdempotencyChecker проверяет, было ли событие уже обработано
type IdempotencyChecker struct {
	repo   repository.ProcessedEventRepository
	logger *zap.Logger
}

// NewIdempotencyChecker создает новый checker
func NewIdempotencyChecker(repo repository.ProcessedEventRepository, logger *zap.Logger) *IdempotencyChecker {
	return &IdempotencyChecker{
		repo:   repo,
		logger: logger,
	}
}

// IsProcessed проверяет, было ли событие обработано
func (c *IdempotencyChecker) IsProcessed(ctx context.Context, eventID string) (bool, error) {
	if eventID == "" {
		return false, fmt.Errorf("event_id is required")
	}
	
	id, err := uuid.Parse(eventID)
	if err != nil {
		return false, fmt.Errorf("invalid event_id: %w", err)
	}
	
	return c.repo.IsProcessed(ctx, id)
}

// MarkProcessed помечает событие как обработанное
func (c *IdempotencyChecker) MarkProcessed(ctx context.Context, eventID string, eventType string) error {
	if eventID == "" {
		return fmt.Errorf("event_id is required")
	}
	
	id, err := uuid.Parse(eventID)
	if err != nil {
		return fmt.Errorf("invalid event_id: %w", err)
	}
	
	return c.repo.MarkProcessed(ctx, id, eventType)
}

