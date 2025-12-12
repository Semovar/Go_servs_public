package events

import (
	"context"
	"parser/internal/repository"
	"time"

	"go.uber.org/zap"
)

// OutboxWorker обрабатывает outbox events для публикации в Kafka
type OutboxWorker struct {
	outboxRepo repository.OutboxRepository
	kafka      KafkaProducer
	logger     *zap.Logger
	interval   time.Duration
}

// KafkaProducer интерфейс для публикации в Kafka
type KafkaProducer interface {
	Publish(ctx context.Context, topic string, payload map[string]interface{}) error
}

// NewOutboxWorker создает новый outbox worker
func NewOutboxWorker(
	outboxRepo repository.OutboxRepository,
	kafka KafkaProducer,
	logger *zap.Logger,
) *OutboxWorker {
	return &OutboxWorker{
		outboxRepo: outboxRepo,
		kafka:      kafka,
		logger:     logger,
		interval:   5 * time.Second,
	}
}

// Start запускает worker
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
		if err := w.kafka.Publish(ctx, event.Topic, event.Payload); err != nil {
			w.logger.Error("failed to publish event",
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

