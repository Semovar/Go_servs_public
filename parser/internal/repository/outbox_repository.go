package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"parser/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxRepository интерфейс для работы с outbox events
type OutboxRepository interface {
	Create(ctx context.Context, event *models.OutboxEvent) error
	GetUnsent(ctx context.Context, limit int) ([]*models.OutboxEvent, error)
	MarkSent(ctx context.Context, id uuid.UUID) error
	IncrementRetry(ctx context.Context, id uuid.UUID) error
}

// outboxRepo реализация OutboxRepository
type outboxRepo struct {
	db *pgxpool.Pool
}

// NewOutboxRepository создает новый репозиторий outbox
func NewOutboxRepository(db *pgxpool.Pool) OutboxRepository {
	return &outboxRepo{db: db}
}

func (r *outboxRepo) Create(ctx context.Context, event *models.OutboxEvent) error {
	query := `
		INSERT INTO outbox_events (id, topic, payload, created_at, retry_count, schema_version, event_key)
		VALUES ($1, $2, $3::jsonb, $4, $5, $6, $7)
	`
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	schemaVersion := event.SchemaVersion
	if schemaVersion == "" {
		schemaVersion = "1.0"
	}

	_, err = r.db.Exec(ctx, query, event.ID, event.Topic, payloadJSON, event.CreatedAt, event.RetryCount, schemaVersion, event.EventKey)
	return err
}

func (r *outboxRepo) GetUnsent(ctx context.Context, limit int) ([]*models.OutboxEvent, error) {
	query := `
		SELECT id, topic, payload, created_at, sent_at, retry_count, schema_version, event_key
		FROM outbox_events
		WHERE sent_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
	`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.OutboxEvent
	for rows.Next() {
		var event models.OutboxEvent
		var payloadJSON []byte
		var sentAt sql.NullTime
		var schemaVersion sql.NullString
		var eventKey sql.NullString
		err := rows.Scan(&event.ID, &event.Topic, &payloadJSON, &event.CreatedAt, &sentAt, &event.RetryCount, &schemaVersion, &eventKey)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(payloadJSON, &event.Payload); err != nil {
			return nil, fmt.Errorf("failed to unmarshal payload: %w", err)
		}

		if sentAt.Valid {
			event.SentAt = &sentAt.Time
		}

		if schemaVersion.Valid {
			event.SchemaVersion = schemaVersion.String
		} else {
			event.SchemaVersion = "1.0"
		}

		if eventKey.Valid {
			event.EventKey = eventKey.String
		}

		events = append(events, &event)
	}

	return events, rows.Err()
}

func (r *outboxRepo) MarkSent(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE outbox_events SET sent_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *outboxRepo) IncrementRetry(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE outbox_events SET retry_count = retry_count + 1 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

