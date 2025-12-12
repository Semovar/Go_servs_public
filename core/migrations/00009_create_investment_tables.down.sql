-- +goose Down
DROP TABLE IF EXISTS investment_transactions;
DROP TABLE IF EXISTS positions;
DROP TABLE IF EXISTS asset_prices;
DROP TABLE IF EXISTS assets;
DROP TABLE IF EXISTS investment_accounts;
