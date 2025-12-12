-- Миграция для Outbox Pattern в Parser Service

-- Таблица для outbox events
CREATE TABLE IF NOT EXISTS parser_outbox_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    topic TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    sent_at TIMESTAMPTZ,
    retry_count INTEGER DEFAULT 0,
    schema_version TEXT DEFAULT '1.0',
    event_key TEXT -- Для партиционирования (tenant_id)
);

CREATE INDEX IF NOT EXISTS idx_parser_outbox_events_unsent ON parser_outbox_events(sent_at) WHERE sent_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_parser_outbox_events_created ON parser_outbox_events(created_at);
CREATE INDEX IF NOT EXISTS idx_parser_outbox_events_key ON parser_outbox_events(event_key);

