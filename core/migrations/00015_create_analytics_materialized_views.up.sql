-- +goose Up
-- Migration: Create materialized views for analytics
-- Используем tenant_id вместо user_id (архитектурное решение)

-- ================================
-- 1. user_daily_summary
-- ================================
CREATE MATERIALIZED VIEW IF NOT EXISTS user_daily_summary AS
SELECT 
    t.tenant_id AS user_id,
    t.transaction_date AS date,
    COALESCE(SUM(CASE 
        WHEN t.category_id IS NOT NULL THEN
            CASE WHEN c.type = 'income' THEN ABS(t.amount) ELSE 0 END
        ELSE
            CASE WHEN t.amount > 0 THEN t.amount ELSE 0 END
    END), 0) AS income,
    COALESCE(SUM(CASE 
        WHEN t.category_id IS NOT NULL THEN
            CASE WHEN c.type = 'expense' THEN ABS(t.amount) ELSE 0 END
        ELSE
            CASE WHEN t.amount < 0 THEN ABS(t.amount) ELSE 0 END
    END), 0) AS expense,
    COALESCE(SUM(t.amount), 0) AS balance
FROM transactions t
LEFT JOIN categories c ON t.category_id = c.id AND t.tenant_id = c.tenant_id
GROUP BY t.tenant_id, t.transaction_date;

-- Индексы для user_daily_summary (уникальный индекс для CONCURRENTLY refresh)
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_daily_summary_unique ON user_daily_summary(user_id, date);
CREATE INDEX IF NOT EXISTS idx_user_daily_summary_date ON user_daily_summary(date DESC);

-- ================================
-- 2. category_monthly_summary
-- ================================
CREATE MATERIALIZED VIEW IF NOT EXISTS category_monthly_summary AS
SELECT 
    t.tenant_id AS user_id,
    DATE_TRUNC('month', t.transaction_date)::DATE AS month,
    COALESCE(c.id, '00000000-0000-0000-0000-000000000000'::UUID) AS category,
    COALESCE(c.name, 'Uncategorized') AS category_name,
    COALESCE(SUM(t.amount), 0) AS amount,
    COUNT(*) AS transaction_count
FROM transactions t
LEFT JOIN categories c ON t.category_id = c.id AND t.tenant_id = c.tenant_id
WHERE t.transaction_date IS NOT NULL
GROUP BY t.tenant_id, DATE_TRUNC('month', t.transaction_date), c.id, c.name;

-- Индексы для category_monthly_summary (уникальный индекс для CONCURRENTLY refresh)
CREATE UNIQUE INDEX IF NOT EXISTS idx_category_monthly_summary_unique ON category_monthly_summary(user_id, month, category);
CREATE INDEX IF NOT EXISTS idx_category_monthly_summary_month ON category_monthly_summary(month DESC);

-- Комментарии
COMMENT ON MATERIALIZED VIEW user_daily_summary IS 'Ежедневная сводка по пользователям (доходы, расходы, баланс)';
COMMENT ON MATERIALIZED VIEW category_monthly_summary IS 'Месячная сводка по категориям для каждого пользователя';

