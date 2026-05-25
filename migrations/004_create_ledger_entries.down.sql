-- Drop triggers and function
DROP TRIGGER IF EXISTS prevent_ledger_delete ON ledger_entries;
DROP TRIGGER IF EXISTS prevent_ledger_update ON ledger_entries;
DROP FUNCTION IF EXISTS prevent_ledger_modification();

-- Drop ledger_entries table and related objects
DROP INDEX IF EXISTS idx_ledger_account_asset;
DROP INDEX IF EXISTS idx_ledger_created_at;
DROP INDEX IF EXISTS idx_ledger_trade_id;
DROP INDEX IF EXISTS idx_ledger_account_id;
DROP TABLE IF EXISTS ledger_entries;

-- Drop custom enum type
DROP TYPE IF EXISTS entry_type;

-- Made with Bob
