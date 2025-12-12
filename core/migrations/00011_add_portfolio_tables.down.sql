-- +goose Down
-- Rollback: Remove portfolio tables

DROP TABLE IF EXISTS optimize_jobs;
DROP TABLE IF EXISTS portfolio_composition;
DROP TABLE IF EXISTS portfolios;

