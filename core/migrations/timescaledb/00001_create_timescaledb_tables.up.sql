-- +goose Up
-- Migration: Create TimescaleDB hypertables for historical investment data
-- Исторические данные: instrument_prices, portfolio_snapshots, portfolio_history
-- Эта миграция применяется ТОЛЬКО к TimescaleDB контейнеру

-- Создаем расширение TimescaleDB (обязательно для этого контейнера)
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- Instrument prices (hypertable для исторических цен инструментов)
CREATE TABLE IF NOT EXISTS instrument_prices (
    time TIMESTAMPTZ NOT NULL,
    instrument_id TEXT NOT NULL,
    price NUMERIC(20, 6) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    source TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Создаем hypertable для instrument_prices
SELECT create_hypertable('instrument_prices', 'time', if_not_exists => TRUE);

-- Индексы для instrument_prices
CREATE INDEX IF NOT EXISTS idx_instrument_prices_instrument_time ON instrument_prices(instrument_id, time DESC);
CREATE INDEX IF NOT EXISTS idx_instrument_prices_time ON instrument_prices(time DESC);

-- Portfolio snapshots (hypertable для снапшотов портфеля)
-- Используем tenant_id вместо user_id для соответствия архитектуре
CREATE TABLE IF NOT EXISTS portfolio_snapshots (
    time TIMESTAMPTZ NOT NULL,
    tenant_id UUID NOT NULL,
    portfolio_id UUID,
    snapshot JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Создаем hypertable для portfolio_snapshots
SELECT create_hypertable('portfolio_snapshots', 'time', if_not_exists => TRUE);

-- Индексы для portfolio_snapshots
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_tenant ON portfolio_snapshots(tenant_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_portfolio ON portfolio_snapshots(portfolio_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_snapshots_time ON portfolio_snapshots(time DESC);

-- Portfolio history (hypertable для истории PnL и NAV портфеля)
-- Используем tenant_id вместо user_id для соответствия архитектуре
CREATE TABLE IF NOT EXISTS portfolio_history (
    time TIMESTAMPTZ NOT NULL,
    tenant_id UUID NOT NULL,
    portfolio_id UUID,
    pnl NUMERIC(20, 6) NOT NULL DEFAULT 0,
    nav NUMERIC(20, 6) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'USD',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Создаем hypertable для portfolio_history
SELECT create_hypertable('portfolio_history', 'time', if_not_exists => TRUE);

-- Индексы для portfolio_history
CREATE INDEX IF NOT EXISTS idx_portfolio_history_tenant ON portfolio_history(tenant_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_history_portfolio ON portfolio_history(portfolio_id);
CREATE INDEX IF NOT EXISTS idx_portfolio_history_time ON portfolio_history(time DESC);

