-- Migration: Setup doorman_user для pgDoorman
-- Создает пользователя и настраивает права доступа
-- Примечание: Эта миграция должна выполняться от имени пользователя с правами CREATE USER (budget_app)

-- Создание пользователя для приложений через pgDoorman
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'doorman_user') THEN
        CREATE USER doorman_user WITH PASSWORD 'doorman_pass';
    END IF;
END
$$;

-- Предоставление прав на подключение к БД
-- Примечание: budget_app является владельцем БД, поэтому может предоставлять права
GRANT CONNECT ON DATABASE budget_saas TO doorman_user;

-- Предоставление прав на схему public
GRANT USAGE ON SCHEMA public TO doorman_user;

-- Предоставление прав на все существующие таблицы в схеме public
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO doorman_user;

-- Предоставление прав на все существующие sequences в схеме public
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO doorman_user;

-- Для будущих таблиц (созданных от имени budget_app через миграции)
-- Это гарантирует, что новые таблицы автоматически получат права для doorman_user
ALTER DEFAULT PRIVILEGES FOR ROLE budget_app IN SCHEMA public 
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO doorman_user;

ALTER DEFAULT PRIVILEGES FOR ROLE budget_app IN SCHEMA public 
    GRANT USAGE, SELECT ON SEQUENCES TO doorman_user;

