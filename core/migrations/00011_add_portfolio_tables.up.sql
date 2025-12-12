-- +goose Up
-- Migration: Add portfolio management tables
-- Portfolios, portfolio composition, optimization jobs

-- Portfolios (отдельная сущность для управления портфелями)
-- Удаляем старую таблицу если существует (из миграции 0001)
DROP TABLE IF EXISTS portfolio_composition CASCADE;
DROP TABLE IF EXISTS portfolios CASCADE;

CREATE TABLE portfolios (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    benchmark VARCHAR(50), -- например, "IMOEX.ME", "SPY", etc
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, name)
);

CREATE INDEX idx_portfolios_tenant ON portfolios(tenant_id);

-- Portfolio composition (активы в портфеле с целевыми долями)
CREATE TABLE portfolio_composition (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    portfolio_id UUID NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES investment_accounts(id) ON DELETE CASCADE,
    asset_id UUID NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    target_percentage DECIMAL(5, 2) NOT NULL CHECK (target_percentage >= 0 AND target_percentage <= 100),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(portfolio_id, account_id, asset_id)
);

CREATE INDEX idx_portfolio_composition_portfolio ON portfolio_composition(portfolio_id);
CREATE INDEX idx_portfolio_composition_account ON portfolio_composition(account_id);
CREATE INDEX idx_portfolio_composition_asset ON portfolio_composition(asset_id);

-- Optimization jobs (асинхронные задачи оптимизации портфеля)
CREATE TABLE optimize_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    portfolio_id UUID REFERENCES portfolios(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, running, completed, failed
    method VARCHAR(50) NOT NULL, -- mpt, black_litterman, etc
    params JSONB NOT NULL, -- параметры оптимизации
    result JSONB, -- результат оптимизации
    error_message TEXT,
    estimated_time_seconds INT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE INDEX idx_optimize_jobs_tenant ON optimize_jobs(tenant_id);
CREATE INDEX idx_optimize_jobs_portfolio ON optimize_jobs(portfolio_id);
CREATE INDEX idx_optimize_jobs_status ON optimize_jobs(status);
CREATE INDEX idx_optimize_jobs_created ON optimize_jobs(created_at DESC);

