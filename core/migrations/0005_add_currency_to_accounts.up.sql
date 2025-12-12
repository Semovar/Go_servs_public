-- Add currency column to accounts table
ALTER TABLE accounts
ADD COLUMN IF NOT EXISTS currency TEXT NOT NULL DEFAULT 'RUB';

-- Add foreign key constraint (only if it doesn't exist)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint 
        WHERE conname = 'fk_accounts_currency' 
        AND conrelid = 'accounts'::regclass
    ) THEN
        ALTER TABLE accounts
        ADD CONSTRAINT fk_accounts_currency
        FOREIGN KEY (currency) REFERENCES currencies(code);
    END IF;
END $$;

-- Create index for currency
CREATE INDEX IF NOT EXISTS idx_accounts_currency ON accounts(currency);

