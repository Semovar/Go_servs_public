-- +goose Down
-- Rollback: Remove migrated data from TimescaleDB
-- ВАЖНО: Данные не возвращаются в PostgreSQL автоматически
-- Для восстановления нужно выполнить обратную миграцию вручную

DELETE FROM portfolio_history WHERE time >= NOW() - INTERVAL '1 day';
DELETE FROM portfolio_snapshots WHERE time >= NOW() - INTERVAL '1 day';
DELETE FROM instrument_prices WHERE source = 'migration_from_postgres';

