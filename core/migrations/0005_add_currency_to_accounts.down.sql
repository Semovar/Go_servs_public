-- Remove currency column from accounts table
ALTER TABLE accounts
DROP CONSTRAINT IF EXISTS fk_accounts_currency;

DROP INDEX IF EXISTS idx_accounts_currency;

ALTER TABLE accounts
DROP COLUMN IF EXISTS currency;

