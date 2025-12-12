-- ===============================
--  SCHEMA: budget_saas (PostgreSQL)
--  Migration: 0001_init
-- ===============================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ===============================
-- Таблица валют
-- ===============================
CREATE TABLE IF NOT EXISTS currencies (
    code TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

INSERT INTO currencies (code, name) VALUES
    ('RUB', 'Российский рубль'),
    ('USD', 'Доллар США'),
    ('EUR', 'Евро')
ON CONFLICT DO NOTHING;

-- ===============================
-- Таблица банков
-- ===============================
CREATE TABLE IF NOT EXISTS banks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    UNIQUE (tenant_id, name)
);

CREATE INDEX IF NOT EXISTS idx_banks_tenant ON banks(tenant_id);

-- ===============================
-- Таблица счетов
-- ===============================
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    account_name TEXT NOT NULL,
    bank_id UUID NOT NULL,
    account_type TEXT NOT NULL CHECK (account_type IN ('debit', 'credit', 'saving', 'cash')),
    credit_limit NUMERIC DEFAULT 0.0,
    interest_rate NUMERIC DEFAULT 0.0,
    description TEXT,
    FOREIGN KEY (bank_id) REFERENCES banks(id) ON DELETE CASCADE,
    UNIQUE (tenant_id, account_name)
);

CREATE INDEX IF NOT EXISTS idx_accounts_tenant ON accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_accounts_bank ON accounts(bank_id);

-- ===============================
-- Надкатегории
-- ===============================
CREATE TABLE IF NOT EXISTS supercategories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    UNIQUE (tenant_id, name)
);

CREATE INDEX IF NOT EXISTS idx_supercategories_tenant ON supercategories(tenant_id);

-- ===============================
-- Категории (доходы/расходы)
-- ===============================
CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('income', 'expense')),
    description TEXT,
    supercategory_id UUID,
    FOREIGN KEY (supercategory_id) REFERENCES supercategories(id) ON DELETE SET NULL,
    UNIQUE (tenant_id, name, type)
);

CREATE INDEX IF NOT EXISTS idx_categories_tenant ON categories(tenant_id);
CREATE INDEX IF NOT EXISTS idx_categories_supercategory ON categories(supercategory_id);

-- ===============================
-- Транзакции (ядро системы)
-- ===============================
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    external_id TEXT,
    account_id UUID NOT NULL,
    category_id UUID,
    amount NUMERIC NOT NULL,
    transaction_date DATE NOT NULL,
    transaction_time TIME NOT NULL,
    description TEXT,
    receipt TEXT,
    currency TEXT NOT NULL DEFAULT 'RUB',
    exchange_rate NUMERIC NOT NULL DEFAULT 1.0,
    predicted_category_id UUID,
    predicted_confidence NUMERIC DEFAULT 0.0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL,
    FOREIGN KEY (predicted_category_id) REFERENCES categories(id) ON DELETE SET NULL,
    FOREIGN KEY (currency) REFERENCES currencies(code)
);

CREATE INDEX IF NOT EXISTS idx_transactions_tenant ON transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_transactions_account ON transactions(account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(transaction_date);
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_tenant_external ON transactions(tenant_id, external_id) WHERE external_id IS NOT NULL;

-- ===============================
-- Цели (накопления)
-- ===============================
CREATE TABLE IF NOT EXISTS goals (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    target_amount NUMERIC NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    current_balance NUMERIC DEFAULT 0.0,
    account_id UUID,
    interest_rate NUMERIC,
    description TEXT,
    FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE SET NULL,
    UNIQUE (tenant_id, name)
);

CREATE INDEX IF NOT EXISTS idx_goals_tenant ON goals(tenant_id);
CREATE INDEX IF NOT EXISTS idx_goals_account ON goals(account_id);

-- ===============================
-- Пополнения целей
-- ===============================
CREATE TABLE IF NOT EXISTS goal_contributions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    goal_id UUID NOT NULL,
    contribution_date DATE NOT NULL,
    contribution_amount NUMERIC NOT NULL,
    FOREIGN KEY (goal_id) REFERENCES goals(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_goal_contributions_tenant ON goal_contributions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_goal_contributions_goal ON goal_contributions(goal_id);
CREATE INDEX IF NOT EXISTS idx_goal_contributions_date ON goal_contributions(contribution_date);

-- ===============================
-- Outbox events для Kafka (outbox pattern)
-- ===============================
CREATE TABLE IF NOT EXISTS outbox_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    topic TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    sent_at TIMESTAMPTZ,
    retry_count INTEGER DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_outbox_events_unsent ON outbox_events(sent_at) WHERE sent_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_outbox_events_created ON outbox_events(created_at);

-- ===============================
-- Batch jobs для идемпотентности
-- ===============================
CREATE TABLE IF NOT EXISTS batch_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    client_request_id TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    transaction_count INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE (tenant_id, client_request_id)
);

CREATE INDEX IF NOT EXISTS idx_batch_jobs_tenant ON batch_jobs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_batch_jobs_status ON batch_jobs(status);

-- ===============================
-- Триггер для автообновления updated_at
-- ===============================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_update_transactions_updated_at ON transactions;
CREATE TRIGGER trg_update_transactions_updated_at
BEFORE UPDATE ON transactions
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- ===============================
-- Триггер на транзакции для автопополнения целей
-- (Оставляем, но также реализуем в service слое для контроля)
-- ===============================
CREATE OR REPLACE FUNCTION fn_after_transaction_insert()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO goal_contributions (tenant_id, goal_id, contribution_date, contribution_amount)
    SELECT g.tenant_id, g.id, NEW.transaction_date, NEW.amount
    FROM goals g
    WHERE g.account_id = NEW.account_id
      AND g.tenant_id = NEW.tenant_id;

    UPDATE goals
    SET current_balance = current_balance + NEW.amount
    WHERE account_id = NEW.account_id
      AND tenant_id = NEW.tenant_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_after_transaction_insert ON transactions;
CREATE TRIGGER trg_after_transaction_insert
AFTER INSERT ON transactions
FOR EACH ROW
EXECUTE FUNCTION fn_after_transaction_insert();

-- ===============================
-- Ценные бумаги (для будущего расширения)
-- ===============================
CREATE TABLE IF NOT EXISTS securities (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    ticker TEXT NOT NULL,
    isin TEXT,
    nsin TEXT,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('stock', 'bond', 'etf', 'crypto')),
    currency TEXT NOT NULL,
    country TEXT,
    sector TEXT,
    FOREIGN KEY (currency) REFERENCES currencies(code)
);

CREATE INDEX IF NOT EXISTS idx_securities_tenant ON securities(tenant_id);
-- Уникальный индекс для (tenant_id, ticker, isin) где isin может быть NULL
-- Используем CREATE UNIQUE INDEX с функцией COALESCE для обработки NULL
CREATE UNIQUE INDEX IF NOT EXISTS idx_securities_tenant_ticker_isin ON securities(tenant_id, ticker, COALESCE(isin, ''));

-- ===============================
-- Брокерские счета (для будущего расширения)
-- ===============================
CREATE TABLE IF NOT EXISTS brokerage_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    account_name TEXT NOT NULL,
    broker_id UUID NOT NULL,
    account_type TEXT NOT NULL CHECK (account_type IN ('iis', 'regular', 'crypto')),
    tax_rate NUMERIC DEFAULT 0.13,
    FOREIGN KEY (broker_id) REFERENCES banks(id) ON DELETE CASCADE,
    UNIQUE (tenant_id, account_name)
);

CREATE INDEX IF NOT EXISTS idx_brokerage_accounts_tenant ON brokerage_accounts(tenant_id);

-- ===============================
-- Активы портфелей (для будущего расширения)
-- ===============================
CREATE TABLE IF NOT EXISTS portfolio_assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    account_id UUID NOT NULL,
    security_id UUID NOT NULL,
    quantity NUMERIC NOT NULL CHECK (quantity > 0),
    current_price NUMERIC CHECK (current_price > 0),
    purchase_price NUMERIC,
    purchase_date DATE,
    security_type TEXT,
    FOREIGN KEY (account_id) REFERENCES brokerage_accounts(id) ON DELETE CASCADE,
    FOREIGN KEY (security_id) REFERENCES securities(id) ON DELETE CASCADE,
    UNIQUE (tenant_id, account_id, security_id)
);

CREATE INDEX IF NOT EXISTS idx_portfolio_assets_tenant ON portfolio_assets(tenant_id);

-- ===============================
-- Портфели (для будущего расширения)
-- ===============================
CREATE TABLE IF NOT EXISTS portfolios (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name TEXT NOT NULL,
    benchmark TEXT,
    description TEXT,
    UNIQUE (tenant_id, name)
);

CREATE INDEX IF NOT EXISTS idx_portfolios_tenant ON portfolios(tenant_id);

CREATE TABLE IF NOT EXISTS portfolio_composition (
    tenant_id UUID NOT NULL,
    portfolio_id UUID NOT NULL,
    asset_id UUID NOT NULL,
    target_percentage NUMERIC,
    FOREIGN KEY (portfolio_id) REFERENCES portfolios(id) ON DELETE CASCADE,
    FOREIGN KEY (asset_id) REFERENCES portfolio_assets(id) ON DELETE CASCADE,
    UNIQUE (tenant_id, portfolio_id, asset_id)
);

CREATE INDEX IF NOT EXISTS idx_portfolio_composition_tenant ON portfolio_composition(tenant_id);

