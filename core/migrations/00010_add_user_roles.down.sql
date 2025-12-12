-- +goose Down
-- Rollback: Remove roles column from users table

DROP INDEX IF EXISTS idx_users_roles;
ALTER TABLE users DROP COLUMN IF EXISTS roles;

