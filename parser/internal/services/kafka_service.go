package services

import (
	"context"
	"fmt"
	"time"

	"parser/internal/models"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// KafkaService публикует события в Kafka
type KafkaService struct {
	writer     *kafka.Writer
	topicPrefix string
	logger     *zap.Logger
}

// NewKafkaService создает новый сервис для работы с Kafka
func NewKafkaService(brokers []string, topicPrefix string, logger *zap.Logger) *KafkaService {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 5 * time.Second,
		Async:        true,
	}

	return &KafkaService{
		writer:      writer,
		topicPrefix: topicPrefix,
		logger:      logger,
	}
}

// PublishCSVParsed публикует событие parser.csv.parsed (используется через Outbox Pattern)
// Этот метод оставлен для обратной совместимости, но рекомендуется использовать Outbox Pattern
func (s *KafkaService) PublishCSVParsed(ctx context.Context, tenantID, accountID uuid.UUID, transactions []models.ParsedTransaction) error {
	// Используется через Outbox Pattern, этот метод не должен вызываться напрямую
	return fmt.Errorf("use Outbox Pattern instead of direct Kafka publishing")
}

// Close закрывает соединение с Kafka
func (s *KafkaService) Close() error {
	return s.writer.Close()
}

