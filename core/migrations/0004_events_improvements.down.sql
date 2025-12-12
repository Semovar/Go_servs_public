-- Откат миграции улучшений событий

DROP TABLE IF EXISTS dlq_events;
DROP TABLE IF EXISTS processed_events;

ALTER TABLE outbox_events DROP COLUMN IF EXISTS schema_version;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS event_key;

