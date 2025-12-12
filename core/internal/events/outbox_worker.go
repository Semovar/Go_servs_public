package events

import (
	"context"
	"core/internal/repository"
	"time"

	"go.uber.org/zap"
)

type OutboxWorker struct {
	outboxRepo repository.OutboxRepository
	producer   *Producer
	logger     *zap.Logger
	interval   time.Duration
}

func NewOutboxWorker(
	outboxRepo repository.OutboxRepository,
	producer *Producer,
	logger *zap.Logger,
) *OutboxWorker {
	return &OutboxWorker{
		outboxRepo: outboxRepo,
		producer:   producer,
		logger:     logger,
		interval:   5 * time.Second,
	}
}

func (w *OutboxWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processOutbox(ctx)
		}
	}
}

func (w *OutboxWorker) processOutbox(ctx context.Context) {
	events, err := w.outboxRepo.GetUnsent(ctx, 100)
	if err != nil {
		w.logger.Error("failed to get unsent events", zap.Error(err))
		return
	}

	for _, event := range events {
		// Используем retry механизм для публикации
		err := RetryHandler(ctx, func() error {
			return w.producer.Publish(ctx, event.Topic, event.Payload)
		}, DefaultRetryConfig(), w.logger)

		if err != nil {
			w.logger.Error("failed to publish event after retries",
				zap.String("event_id", event.ID.String()),
				zap.String("topic", event.Topic),
				zap.Error(err),
			)
			// Increment retry count
			if err := w.outboxRepo.IncrementRetry(ctx, event.ID); err != nil {
				w.logger.Error("failed to increment retry count", zap.Error(err))
			}
			continue
		}

		// Mark as sent
		if err := w.outboxRepo.MarkSent(ctx, event.ID); err != nil {
			w.logger.Error("failed to mark event as sent", zap.Error(err))
		}
	}
}

