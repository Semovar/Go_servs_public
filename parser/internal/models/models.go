package models

import (
	"time"

	"github.com/google/uuid"
)

// ParseJob represents a parsing job
type ParseJob struct {
	ID           uuid.UUID            `json:"id"`
	TenantID     uuid.UUID            `json:"tenant_id"`
	AccountID    uuid.UUID            `json:"account_id"`
	Filename     string               `json:"filename"`
	FileType     string               `json:"file_type"` // csv, pdf
	Status       string               `json:"status"`    // pending, processing, completed, failed
	MinIOKey     string               `json:"minio_key"` // Key in MinIO storage
	Transactions []ParsedTransaction  `json:"transactions,omitempty"` // Parsed transactions (only when completed)
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	Error        *string              `json:"error,omitempty"`
}

// ParsedTransaction represents a transaction parsed from file
type ParsedTransaction struct {
	Amount      float64  `json:"amount"`
	Description string   `json:"description"`
	Date        string   `json:"date"` // YYYY-MM-DD
	Time        *string  `json:"time,omitempty"` // HH:MM:SS
	Currency    string   `json:"currency"`
	ExternalID  *string  `json:"external_id,omitempty"`
	CategoryID  *string  `json:"category_id,omitempty"` // UUID string
}

// ParseResult represents the result of parsing (used internally by parsers)
type ParseResult struct {
	Transactions  []ParsedTransaction `json:"transactions"`
	AccountNumbers []string            `json:"account_numbers"`
}

// ParseResultResponse represents the API response for parse result
type ParseResultResponse struct {
	JobID       string              `json:"job_id"`
	TenantID    string              `json:"tenant_id"`
	AccountID   string              `json:"account_id"`
	Status      string              `json:"status"`
	Transactions []ParsedTransaction `json:"transactions,omitempty"`
	Error       *string             `json:"error,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// OutboxEvent представляет событие для отправки в Kafka (Outbox Pattern)
type OutboxEvent struct {
	ID            uuid.UUID              `json:"id" db:"id"`
	Topic         string                 `json:"topic" db:"topic"`
	Payload       map[string]interface{} `json:"payload" db:"payload"`
	CreatedAt     time.Time              `json:"created_at" db:"created_at"`
	SentAt        *time.Time             `json:"sent_at,omitempty" db:"sent_at"`
	RetryCount    int                    `json:"retry_count" db:"retry_count"`
	SchemaVersion string                 `json:"schema_version,omitempty" db:"schema_version"`
	EventKey      string                 `json:"event_key,omitempty" db:"event_key"` // Для партиционирования
}

