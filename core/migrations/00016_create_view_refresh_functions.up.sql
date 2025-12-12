-- +goose Up
-- Migration: Create functions for refreshing materialized views
-- Поддержка on-demand refresh и scheduled refresh

-- ================================
-- Функция для обновления всех аналитических views
-- SECURITY DEFINER позволяет выполнять от имени владельца функции
-- ================================
CREATE OR REPLACE FUNCTION refresh_analytics_views()
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY user_daily_summary;
    REFRESH MATERIALIZED VIEW CONCURRENTLY category_monthly_summary;
END;
$$ LANGUAGE plpgsql;

-- ================================
-- Функция для обновления user_daily_summary
-- SECURITY DEFINER позволяет выполнять от имени владельца функции
-- ================================
CREATE OR REPLACE FUNCTION refresh_user_daily_summary()
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY user_daily_summary;
END;
$$ LANGUAGE plpgsql;

-- ================================
-- Функция для обновления category_monthly_summary
-- SECURITY DEFINER позволяет выполнять от имени владельца функции
-- ================================
CREATE OR REPLACE FUNCTION refresh_category_monthly_summary()
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY category_monthly_summary;
END;
$$ LANGUAGE plpgsql;

-- ================================
-- Функция для обновления views для конкретного пользователя (tenant)
-- SECURITY DEFINER позволяет выполнять от имени владельца функции
-- ================================
CREATE OR REPLACE FUNCTION refresh_analytics_views_for_user(p_user_id UUID)
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    -- Для user_daily_summary - пересоздаем только для конкретного пользователя
    -- (CONCURRENTLY не поддерживает WHERE, поэтому делаем полный refresh)
    -- В production можно использовать более сложную логику с партиционированием
    REFRESH MATERIALIZED VIEW CONCURRENTLY user_daily_summary;
    REFRESH MATERIALIZED VIEW CONCURRENTLY category_monthly_summary;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION refresh_analytics_views() IS 'Обновляет все аналитические materialized views';
COMMENT ON FUNCTION refresh_user_daily_summary() IS 'Обновляет user_daily_summary view';
COMMENT ON FUNCTION refresh_category_monthly_summary() IS 'Обновляет category_monthly_summary view';
COMMENT ON FUNCTION refresh_analytics_views_for_user(UUID) IS 'Обновляет аналитические views для конкретного пользователя';

