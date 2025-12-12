-- +goose Down
-- Rollback: Remove TimescaleDB hypertables

DROP TABLE IF EXISTS portfolio_history;
DROP TABLE IF EXISTS portfolio_snapshots;
DROP TABLE IF EXISTS instrument_prices;

