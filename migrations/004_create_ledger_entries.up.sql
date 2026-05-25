-- Create custom enum type for entry type
CREATE TYPE entry_type AS ENUM ('DEBIT', 'CREDIT');

-- Create ledger_entries table (append-only)
CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trade_id UUID NOT NULL REFERENCES trades(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    entry_type entry_type NOT NULL,
    asset VARCHAR(20) NOT NULL,
    amount NUMERIC(30,8) NOT NULL CHECK (amount > 0),
    balance_before NUMERIC(30,8) NOT NULL CHECK (balance_before >= 0),
    balance_after NUMERIC(30,8) NOT NULL CHECK (balance_after >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_ledger_account_id ON ledger_entries(account_id);
CREATE INDEX IF NOT EXISTS idx_ledger_trade_id ON ledger_entries(trade_id);
CREATE INDEX IF NOT EXISTS idx_ledger_created_at ON ledger_entries(created_at);
CREATE INDEX IF NOT EXISTS idx_ledger_account_asset ON ledger_entries(account_id, asset);

-- Add comments for documentation
COMMENT ON TABLE ledger_entries IS 'Append-only double-entry ledger for all balance changes';
COMMENT ON COLUMN ledger_entries.entry_type IS 'DEBIT (decrease) or CREDIT (increase)';
COMMENT ON COLUMN ledger_entries.amount IS 'Always positive; direction determined by entry_type';
COMMENT ON COLUMN ledger_entries.balance_before IS 'Account balance before this entry';
COMMENT ON COLUMN ledger_entries.balance_after IS 'Account balance after this entry';
COMMENT ON COLUMN ledger_entries.created_at IS 'Immutable audit timestamp';

-- Add constraint to ensure ledger entries are never updated or deleted
-- This is enforced at the application level, but we add a trigger for extra safety
CREATE OR REPLACE FUNCTION prevent_ledger_modification()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Ledger entries are immutable and cannot be modified or deleted';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER prevent_ledger_update
    BEFORE UPDATE ON ledger_entries
    FOR EACH ROW
    EXECUTE FUNCTION prevent_ledger_modification();

CREATE TRIGGER prevent_ledger_delete
    BEFORE DELETE ON ledger_entries
    FOR EACH ROW
    EXECUTE FUNCTION prevent_ledger_modification();

-- Made with Bob
