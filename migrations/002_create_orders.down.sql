-- Drop orders table and related objects
DROP INDEX IF EXISTS idx_orders_status;
DROP INDEX IF EXISTS idx_orders_account_id;
DROP INDEX IF EXISTS idx_orders_created_at;
DROP INDEX IF EXISTS idx_orders_symbol_side_status;
DROP TABLE IF EXISTS orders;

-- Drop custom enum types
DROP TYPE IF EXISTS order_status;
DROP TYPE IF EXISTS order_type;
DROP TYPE IF EXISTS order_side;

-- Made with Bob
