-- +goose Up
-- Migration: Add roles column to users table
-- Добавляет поддержку ролей для пользователей (user, admin)

-- Добавляем колонку roles (массив строк)
ALTER TABLE users ADD COLUMN IF NOT EXISTS roles TEXT[] DEFAULT ARRAY['user']::TEXT[];

-- Обновляем существующих пользователей
UPDATE users SET roles = ARRAY['user']::TEXT[] WHERE roles IS NULL;

-- Обновляем админа если есть
UPDATE users SET roles = ARRAY['user', 'admin']::TEXT[] WHERE email = 'admin@example.com';

-- Создаем индекс для быстрого поиска по ролям
CREATE INDEX IF NOT EXISTS idx_users_roles ON users USING GIN(roles);

-- Комментарий к колонке
COMMENT ON COLUMN users.roles IS 'Массив ролей пользователя: user, admin';

