-- +goose Down
-- Migration: Drop view refresh functions

DROP FUNCTION IF EXISTS refresh_analytics_views_for_user(UUID);
DROP FUNCTION IF EXISTS refresh_category_monthly_summary();
DROP FUNCTION IF EXISTS refresh_user_daily_summary();
DROP FUNCTION IF EXISTS refresh_analytics_views();

