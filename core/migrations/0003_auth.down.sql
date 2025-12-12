-- Rollback migration 0003_auth

DROP TRIGGER IF EXISTS trg_update_users_updated_at ON users;
DROP TRIGGER IF EXISTS trg_update_tenants_updated_at ON tenants;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tenants;
