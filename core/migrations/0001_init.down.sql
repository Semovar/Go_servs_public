-- Rollback migration 0001_init

DROP TRIGGER IF EXISTS trg_after_transaction_insert ON transactions;
DROP TRIGGER IF EXISTS trg_update_transactions_updated_at ON transactions;
DROP FUNCTION IF EXISTS fn_after_transaction_insert();
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS portfolio_composition;
DROP TABLE IF EXISTS portfolios;
DROP TABLE IF EXISTS portfolio_assets;
DROP TABLE IF EXISTS brokerage_accounts;
DROP TABLE IF EXISTS securities;
DROP TABLE IF EXISTS batch_jobs;
DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS goal_contributions;
DROP TABLE IF EXISTS goals;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS supercategories;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS banks;
DROP TABLE IF EXISTS currencies;

