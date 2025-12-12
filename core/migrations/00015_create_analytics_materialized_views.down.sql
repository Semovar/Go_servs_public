-- +goose Down
-- Migration: Drop materialized views for analytics

DROP MATERIALIZED VIEW IF EXISTS category_monthly_summary;
DROP MATERIALIZED VIEW IF EXISTS user_daily_summary;

