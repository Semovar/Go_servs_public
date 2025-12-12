-- +goose Up
-- Migration: Migrate historical data from PostgreSQL to TimescaleDB
-- Перенос данных из PostgreSQL (asset_prices) в TimescaleDB (instrument_prices)
-- Перенос данных портфелей в portfolio_snapshots и portfolio_history
-- После миграции данные удаляются из PostgreSQL

-- Создаем расширение dblink для подключения к PostgreSQL
CREATE EXTENSION IF NOT EXISTS dblink;

-- ================================
-- 1. Миграция цен активов из PostgreSQL в TimescaleDB
-- ================================
-- Используем dblink для подключения к PostgreSQL и чтения данных
DO $$
DECLARE
    postgres_conn TEXT;
    migrated_count INTEGER;
BEGIN
    -- Строка подключения к PostgreSQL
    -- Используем значения по умолчанию из docker-compose.infra.yml
    -- host=postgres - имя сервиса PostgreSQL в docker-compose
    postgres_conn := 'host=postgres port=5432 dbname=budget_saas user=budget_app password=5326';
    
    -- Мигрируем данные из asset_prices в instrument_prices
    INSERT INTO instrument_prices (time, instrument_id, price, currency, source, created_at)
    SELECT 
        date::TIMESTAMPTZ AS time,
        asset_id::TEXT AS instrument_id,
        close AS price,
        COALESCE(currency, 'USD') AS currency,
        'migration_from_postgres' AS source,
        COALESCE(created_at, NOW()) AS created_at
    FROM dblink(postgres_conn, 
        'SELECT ap.date, ap.asset_id, ap.close, a.currency, ap.created_at 
         FROM asset_prices ap 
         JOIN assets a ON ap.asset_id = a.id') 
    AS t(date DATE, asset_id UUID, close NUMERIC, currency VARCHAR(3), created_at TIMESTAMPTZ)
    WHERE NOT EXISTS (
        SELECT 1 FROM instrument_prices ip 
        WHERE ip.instrument_id = t.asset_id::TEXT 
        AND ip.time = t.date::TIMESTAMPTZ
    );
    
    GET DIAGNOSTICS migrated_count = ROW_COUNT;
    RAISE NOTICE 'Migrated % rows from asset_prices to instrument_prices', migrated_count;
    
    -- Удаляем мигрированные данные из PostgreSQL
    PERFORM dblink_exec(postgres_conn, 
        'DELETE FROM asset_prices WHERE EXISTS (
            SELECT 1 FROM instrument_prices ip 
            WHERE ip.instrument_id = asset_prices.asset_id::TEXT 
            AND ip.time = asset_prices.date::TIMESTAMPTZ
            AND ip.source = ''migration_from_postgres''
        )');
    
    RAISE NOTICE 'Deleted migrated data from PostgreSQL asset_prices';
END $$;

-- ================================
-- 2. Создание начальных снапшотов портфелей
-- ================================
DO $$
DECLARE
    postgres_conn TEXT;
    migrated_count INTEGER;
BEGIN
    -- Используем те же параметры подключения
    postgres_conn := 'host=postgres port=5432 dbname=budget_saas user=budget_app password=5326';
    
    -- Создаем снапшоты для существующих портфелей
    INSERT INTO portfolio_snapshots (time, tenant_id, portfolio_id, snapshot, created_at)
    SELECT 
        NOW() AS time,
        tenant_id,
        portfolio_id,
        jsonb_build_object(
            'portfolio_id', portfolio_id,
            'portfolio_name', portfolio_name,
            'snapshot_time', NOW(),
            'positions', positions
        ) AS snapshot,
        NOW() AS created_at
    FROM dblink(postgres_conn,
        'SELECT 
            p.id AS portfolio_id,
            p.tenant_id,
            p.name AS portfolio_name,
            COALESCE(
                jsonb_agg(
                    jsonb_build_object(
                        ''asset_id'', pc.asset_id,
                        ''account_id'', pc.account_id,
                        ''target_percentage'', pc.target_percentage
                    )
                ) FILTER (WHERE pc.id IS NOT NULL),
                ''[]''::jsonb
            ) AS positions
         FROM portfolios p
         LEFT JOIN portfolio_composition pc ON p.id = pc.portfolio_id
         GROUP BY p.id, p.tenant_id, p.name')
    AS t(portfolio_id UUID, tenant_id UUID, portfolio_name TEXT, positions JSONB)
    WHERE NOT EXISTS (
        SELECT 1 FROM portfolio_snapshots ps 
        WHERE ps.portfolio_id = t.portfolio_id 
        AND ps.time >= NOW() - INTERVAL '1 day'
    );
    
    GET DIAGNOSTICS migrated_count = ROW_COUNT;
    RAISE NOTICE 'Created % portfolio snapshots', migrated_count;
END $$;

-- ================================
-- 3. Создание начальной истории портфелей
-- ================================
DO $$
DECLARE
    postgres_conn TEXT;
    migrated_count INTEGER;
BEGIN
    -- Используем те же параметры подключения
    postgres_conn := 'host=postgres port=5432 dbname=budget_saas user=budget_app password=5326';
    
    -- Создаем начальные записи истории на основе текущих позиций
    INSERT INTO portfolio_history (time, tenant_id, portfolio_id, pnl, nav, currency, created_at)
    SELECT 
        NOW() AS time,
        tenant_id,
        portfolio_id,
        0.0 AS pnl, -- Начальный PnL = 0
        COALESCE(nav, 0.0) AS nav,
        'USD' AS currency,
        NOW() AS created_at
    FROM dblink(postgres_conn,
        'SELECT 
            p.id AS portfolio_id,
            p.tenant_id,
            COALESCE(
                SUM(COALESCE(pos.quantity * COALESCE(ap.close, pos.average_cost), 0)),
                0.0
            ) AS nav
         FROM portfolios p
         LEFT JOIN portfolio_composition pc ON p.id = pc.portfolio_id
         LEFT JOIN positions pos ON pc.account_id = pos.account_id AND pc.asset_id = pos.asset_id
         LEFT JOIN assets a ON pos.asset_id = a.id
         LEFT JOIN LATERAL (
             SELECT close FROM asset_prices 
             WHERE asset_id = pos.asset_id 
             ORDER BY date DESC 
             LIMIT 1
         ) ap ON true
         GROUP BY p.id, p.tenant_id')
    AS t(portfolio_id UUID, tenant_id UUID, nav NUMERIC)
    WHERE NOT EXISTS (
        SELECT 1 FROM portfolio_history ph 
        WHERE ph.portfolio_id = t.portfolio_id 
        AND ph.time >= NOW() - INTERVAL '1 day'
    );
    
    GET DIAGNOSTICS migrated_count = ROW_COUNT;
    RAISE NOTICE 'Created % portfolio history records', migrated_count;
END $$;

