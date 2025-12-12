package events

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// EventSchemaVersion версия схемы события
const (
	EventSchemaVersionV1 = "1.0"
	EventSchemaVersionV2 = "2.0"
)

// EventEnvelope обертка для всех событий Kafka
type EventEnvelope struct {
	SchemaVersion string                 `json:"schema_version"`
	EventID       string                 `json:"event_id"`
	EventType     string                 `json:"event_type"`
	Timestamp     string                 `json:"timestamp"`
	TenantID      string                 `json:"tenant_id,omitempty"` // Для партиционирования
	Payload       map[string]interface{} `json:"payload"`
}

// NewEventEnvelope создает новую обертку события
func NewEventEnvelope(eventType string, tenantID uuid.UUID, payload map[string]interface{}) *EventEnvelope {
	return &EventEnvelope{
		SchemaVersion: EventSchemaVersionV1,
		EventID:       uuid.New().String(),
		EventType:     eventType,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		TenantID:      tenantID.String(),
		Payload:       payload,
	}
}

// Validate проверяет структуру события
func (e *EventEnvelope) Validate() error {
	if e.SchemaVersion == "" {
		return fmt.Errorf("schema_version is required")
	}
	if e.EventID == "" {
		return fmt.Errorf("event_id is required")
	}
	if e.EventType == "" {
		return fmt.Errorf("event_type is required")
	}
	if e.Timestamp == "" {
		return fmt.Errorf("timestamp is required")
	}
	if e.Payload == nil {
		return fmt.Errorf("payload is required")
	}
	return nil
}

// ToMap преобразует событие в map для публикации
func (e *EventEnvelope) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"schema_version": e.SchemaVersion,
		"event_id":       e.EventID,
		"event_type":     e.EventType,
		"timestamp":      e.Timestamp,
		"tenant_id":      e.TenantID,
		"payload":        e.Payload,
	}
}

// ParseEventEnvelope парсит событие из JSON
func ParseEventEnvelope(data []byte) (*EventEnvelope, error) {
	var envelope EventEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}
	
	if err := envelope.Validate(); err != nil {
		return nil, fmt.Errorf("invalid event: %w", err)
	}
	
	return &envelope, nil
}

// EventTypes типы событий
const (
	EventTypeTransactionCreated   = "transactions.created"
	EventTypeTransactionUpdated   = "transactions.updated"
	EventTypeTransactionClassified = "transactions.classified"
	EventTypeParserCSVParsed      = "parser.csv.parsed"
	EventTypeMLRetrainRequest     = "ml.retrain.request"
	EventTypeMLRetrainStatus      = "ml.retrain.status"
	EventTypeMLModelDeployed      = "ml.model.deployed"
)

// TopicVersions маппинг топиков на версии
var TopicVersions = map[string]string{
	EventTypeTransactionCreated:   "v1",
	EventTypeTransactionUpdated:   "v1",
	EventTypeTransactionClassified: "v1",
	EventTypeParserCSVParsed:      "v1",
	EventTypeMLRetrainRequest:     "v1",
	EventTypeMLRetrainStatus:      "v1",
	EventTypeMLModelDeployed:      "v1",
}

// GetTopicName возвращает полное имя топика с версией
func GetTopicName(topicPrefix, eventType string) string {
	version := TopicVersions[eventType]
	if version == "" {
		version = "v1"
	}
	return fmt.Sprintf("%s.%s.%s", topicPrefix, eventType, version)
}

