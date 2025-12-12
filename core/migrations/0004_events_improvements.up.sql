-- Миграция для улучшений Kafka событий
-- Добавляет таблицы для идемпотентности, DLQ и версионирования

-- Таблица для отслеживания обработанных событий (идемпотентность)
CREATE TABLE IF NOT EXISTS processed_events (
    id UUID PRIMARY KEY,
    event_type TEXT NOT NULL,
    processed_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(id)
);

CREATE INDEX IF NOT EXISTS idx_processed_events_type ON processed_events(event_type);
CREATE INDEX IF NOT EXISTS idx_processed_events_processed_at ON processed_events(processed_at);

-- Таблица для Dead Letter Queue
CREATE TABLE IF NOT EXISTS dlq_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    original_event_id UUID NOT NULL,
    topic TEXT NOT NULL,
    payload JSONB NOT NULL,
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 5,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_retry_at TIMESTAMPTZ,
    tenant_id UUID
);

CREATE INDEX IF NOT EXISTS idx_dlq_events_topic ON dlq_events(topic);
CREATE INDEX IF NOT EXISTS idx_dlq_events_tenant ON dlq_events(tenant_id);
CREATE INDEX IF NOT EXISTS idx_dlq_events_created ON dlq_events(created_at);

-- Добавляем версию схемы в outbox_events
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS schema_version TEXT DEFAULT '1.0';
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS event_key TEXT; -- Для партиционирования (tenant_id)

CREATE INDEX IF NOT EXISTS idx_outbox_events_key ON outbox_events(event_key);

