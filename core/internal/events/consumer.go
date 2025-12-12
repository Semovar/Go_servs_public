package events

import (
	"context"
	"core/internal/repository"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// Consumer handles consuming messages from Kafka topics
type Consumer struct {
	reader           *kafka.Reader
	logger           *zap.Logger
	handler          MessageHandler
	idempotencyChecker *IdempotencyChecker
	dlqService       *DLQService
	retryConfig      RetryConfig
}

// MessageHandler defines the interface for handling consumed messages
type MessageHandler interface {
	HandleMessage(ctx context.Context, topic string, payload map[string]interface{}) error
}

// NewConsumer creates a new Kafka consumer
func NewConsumer(
	brokers []string,
	groupID string,
	topic string,
	topicPrefix string,
	logger *zap.Logger,
	processedEventRepo repository.ProcessedEventRepository,
	dlqRepo repository.DLQRepository,
) *Consumer {
	// Используем версионирование топиков
	fullTopic := GetTopicName(topicPrefix, topic)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:         brokers,
		Topic:           fullTopic,
		GroupID:         groupID,
		MinBytes:        10e3, // 10KB
		MaxBytes:        10e6, // 10MB
		MaxWait:         1 * time.Second,
		ReadBackoffMin:  100 * time.Millisecond,
		ReadBackoffMax:  1 * time.Second,
		CommitInterval: time.Second,
	})

	idempotencyChecker := NewIdempotencyChecker(processedEventRepo, logger)
	dlqService := NewDLQService(dlqRepo, logger)

	return &Consumer{
		reader:            reader,
		logger:            logger,
		idempotencyChecker: idempotencyChecker,
		dlqService:        dlqService,
		retryConfig:       DefaultRetryConfig(),
	}
}

// SetHandler sets the message handler
func (c *Consumer) SetHandler(handler MessageHandler) {
	c.handler = handler
}

// Start starts consuming messages
func (c *Consumer) Start(ctx context.Context) error {
	if c.handler == nil {
		return fmt.Errorf("message handler not set")
	}

	c.logger.Info("starting kafka consumer",
		zap.String("topic", c.reader.Config().Topic),
		zap.String("group_id", c.reader.Config().GroupID),
	)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("stopping kafka consumer")
			return c.reader.Close()
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if err == context.Canceled {
					return nil
				}
				c.logger.Error("failed to fetch message",
					zap.Error(err),
				)
				time.Sleep(1 * time.Second)
				continue
			}

			// Parse message envelope
			envelope, err := ParseEventEnvelope(msg.Value)
			if err != nil {
				c.logger.Error("failed to parse event envelope",
					zap.Error(err),
					zap.String("topic", msg.Topic),
					zap.Int("partition", msg.Partition),
					zap.Int64("offset", msg.Offset),
				)
				// Commit even if parsing failed to avoid reprocessing corrupted messages
				if err := c.reader.CommitMessages(ctx, msg); err != nil {
					c.logger.Error("failed to commit message", zap.Error(err))
				}
				continue
			}

			// Check idempotency
			processed, err := c.idempotencyChecker.IsProcessed(ctx, envelope.EventID)
			if err != nil {
				c.logger.Error("failed to check idempotency",
					zap.Error(err),
					zap.String("event_id", envelope.EventID),
				)
				// Don't commit - retry later
				continue
			}

			if processed {
				c.logger.Info("event already processed, skipping",
					zap.String("event_id", envelope.EventID),
					zap.String("event_type", envelope.EventType),
				)
				// Commit to move forward
				if err := c.reader.CommitMessages(ctx, msg); err != nil {
					c.logger.Error("failed to commit message", zap.Error(err))
				}
				continue
			}

			// Handle message with retry
			var handleErr error
			err = RetryHandler(ctx, func() error {
				handleErr = c.handler.HandleMessage(ctx, msg.Topic, envelope.ToMap())
				return handleErr
			}, c.retryConfig, c.logger)

			if err != nil {
				// All retries failed - send to DLQ
				var tenantID *uuid.UUID
				if envelope.TenantID != "" {
					if id, parseErr := uuid.Parse(envelope.TenantID); parseErr == nil {
						tenantID = &id
					}
				}

				originalEventID, _ := uuid.Parse(envelope.EventID)
				dlqErr := c.dlqService.AddToDLQ(
					ctx,
					originalEventID,
					msg.Topic,
					envelope.ToMap(),
					err.Error(),
					tenantID,
				)
				if dlqErr != nil {
					c.logger.Error("failed to add event to DLQ",
						zap.Error(dlqErr),
						zap.String("event_id", envelope.EventID),
					)
				}

				c.logger.Error("failed to handle message after retries",
					zap.Error(err),
					zap.String("event_id", envelope.EventID),
					zap.String("topic", msg.Topic),
					zap.Int("partition", msg.Partition),
					zap.Int64("offset", msg.Offset),
				)
				// Commit to move forward (event is in DLQ)
				if err := c.reader.CommitMessages(ctx, msg); err != nil {
					c.logger.Error("failed to commit message", zap.Error(err))
				}
				continue
			}

			// Mark as processed
			if err := c.idempotencyChecker.MarkProcessed(ctx, envelope.EventID, envelope.EventType); err != nil {
				c.logger.Error("failed to mark event as processed",
					zap.Error(err),
					zap.String("event_id", envelope.EventID),
					zap.String("event_type", envelope.EventType),
				)
				// Don't commit - retry later
				continue
			}

			// Commit message after successful processing
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				c.logger.Error("failed to commit message", zap.Error(err))
			} else {
				c.logger.Debug("message processed successfully",
					zap.String("event_id", envelope.EventID),
					zap.String("topic", msg.Topic),
					zap.Int("partition", msg.Partition),
					zap.Int64("offset", msg.Offset),
				)
			}
		}
	}
}

// Close closes the consumer
func (c *Consumer) Close() error {
	return c.reader.Close()
}

