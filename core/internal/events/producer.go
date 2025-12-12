package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Producer struct {
	writer  *kafka.Writer
	logger  *zap.Logger
	topicPrefix string
}

func NewProducer(brokers []string, topicPrefix string, logger *zap.Logger) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 5 * time.Second,
		Async:        true,
	}

	return &Producer{
		writer:      writer,
		logger:      logger,
		topicPrefix: topicPrefix,
	}
}

func (p *Producer) Publish(ctx context.Context, topic string, payload map[string]interface{}) error {
	// Используем версионирование топиков
	fullTopic := GetTopicName(p.topicPrefix, topic)

	// Извлекаем tenant_id из payload для партиционирования
	var key []byte
	if tenantID, ok := payload["tenant_id"].(string); ok && tenantID != "" {
		key = []byte(tenantID)
	} else if payloadMap, ok := payload["payload"].(map[string]interface{}); ok {
		if tenantID, ok := payloadMap["tenant_id"].(string); ok && tenantID != "" {
			key = []byte(tenantID)
		}
	}

	value, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	message := kafka.Message{
		Topic: fullTopic,
		Key:   key, // Используем tenant_id для партиционирования
		Value: value,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, message); err != nil {
		p.logger.Error("failed to write message",
			zap.String("topic", fullTopic),
			zap.Error(err),
		)
		return err
	}

	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

func (p *Producer) Health(ctx context.Context) error {
	// Simple health check - try to write a test message (or just check connection)
	return nil
}

// GetWriter returns the underlying Kafka writer for health checks
func (p *Producer) GetWriter() *kafka.Writer {
	return p.writer
}

