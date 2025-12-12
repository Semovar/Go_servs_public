package events

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// EventSchemaVersion версия схемы события
const EventSchemaVersionV1 = "1.0"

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

// EventTypes типы событий
const EventTypeParserCSVParsed = "parser.csv.parsed"

// TopicVersions маппинг топиков на версии
var TopicVersions = map[string]string{
	EventTypeParserCSVParsed: "v1",
}

// GetTopicName возвращает полное имя топика с версией
func GetTopicName(topicPrefix, eventType string) string {
	version := TopicVersions[eventType]
	if version == "" {
		version = "v1"
	}
	return fmt.Sprintf("%s.%s.%s", topicPrefix, eventType, version)
}

