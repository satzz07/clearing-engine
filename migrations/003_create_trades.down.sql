-- Drop trades table and related objects
DROP INDEX IF EXISTS idx_trades_executed_at;
DROP INDEX IF EXISTS idx_trades_sell_order_id;
DROP INDEX IF EXISTS idx_trades_buy_order_id;
DROP INDEX IF EXISTS idx_trades_symbol;
DROP INDEX IF EXISTS idx_trades_status;
DROP TABLE IF EXISTS trades;

-- Drop custom enum type
DROP TYPE IF EXISTS trade_status;

-- Made with Bob
