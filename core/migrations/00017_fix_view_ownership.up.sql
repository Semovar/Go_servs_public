-- +goose Up
-- Migration: Fix ownership of materialized views for refresh functions
-- Исправляет проблему "must be owner of materialized view" при обновлении через doorman_user

-- Изменяем владельца представлений на budget_app (владелец БД)
-- Это необходимо для того, чтобы функции с SECURITY DEFINER могли обновлять представления
ALTER MATERIALIZED VIEW IF EXISTS user_daily_summary OWNER TO budget_app;
ALTER MATERIALIZED VIEW IF EXISTS category_monthly_summary OWNER TO budget_app;

-- Пересоздаем функции с SECURITY DEFINER, чтобы они выполнялись от имени владельца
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

CREATE OR REPLACE FUNCTION refresh_user_daily_summary()
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY user_daily_summary;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION refresh_category_monthly_summary()
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY category_monthly_summary;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION refresh_analytics_views_for_user(p_user_id UUID)
RETURNS void 
SECURITY DEFINER
SET search_path = public
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY user_daily_summary;
    REFRESH MATERIALIZED VIEW CONCURRENTLY category_monthly_summary;
END;
$$ LANGUAGE plpgsql;

-- Даем права на выполнение функций doorman_user
GRANT EXECUTE ON FUNCTION refresh_analytics_views() TO doorman_user;
GRANT EXECUTE ON FUNCTION refresh_user_daily_summary() TO doorman_user;
GRANT EXECUTE ON FUNCTION refresh_category_monthly_summary() TO doorman_user;
GRANT EXECUTE ON FUNCTION refresh_analytics_views_for_user(UUID) TO doorman_user;

