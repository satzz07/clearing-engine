-- Create accounts table
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner VARCHAR(100) NOT NULL,
    asset VARCHAR(20) NOT NULL,
    balance NUMERIC(30,8) NOT NULL CHECK (balance >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(owner, asset)
);

-- Create index for faster lookups
CREATE INDEX IF NOT EXISTS idx_accounts_owner_asset ON accounts(owner, asset);

-- Add comment for documentation
COMMENT ON TABLE accounts IS 'User accounts holding specific assets';
COMMENT ON COLUMN accounts.balance IS 'Current available balance, must be non-negative';

-- Made with Bob
