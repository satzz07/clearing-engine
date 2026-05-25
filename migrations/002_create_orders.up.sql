-- Create custom enum types for orders
CREATE TYPE order_side AS ENUM ('buy', 'sell');
CREATE TYPE order_type AS ENUM ('limit', 'market');
CREATE TYPE order_status AS ENUM ('OPEN', 'PARTIAL', 'FILLED', 'CANCELLED');

-- Create orders table
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id),
    symbol VARCHAR(20) NOT NULL,
    side order_side NOT NULL,
    type order_type NOT NULL,
    price NUMERIC(30,8) NOT NULL,
    quantity NUMERIC(30,8) NOT NULL CHECK (quantity > 0),
    filled_qty NUMERIC(30,8) NOT NULL DEFAULT 0 CHECK (filled_qty >= 0 AND filled_qty <= quantity),
    status order_status NOT NULL DEFAULT 'OPEN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create indexes for efficient order matching and queries
CREATE INDEX IF NOT EXISTS idx_orders_symbol_side_status ON orders(symbol, side, status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
CREATE INDEX IF NOT EXISTS idx_orders_account_id ON orders(account_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

-- Add comments for documentation
COMMENT ON TABLE orders IS 'Buy and sell orders submitted by users';
COMMENT ON COLUMN orders.side IS 'Order direction: buy or sell';
COMMENT ON COLUMN orders.type IS 'Order type: limit or market (v1 supports limit only)';
COMMENT ON COLUMN orders.price IS 'Limit price per unit';
COMMENT ON COLUMN orders.quantity IS 'Total quantity requested';
COMMENT ON COLUMN orders.filled_qty IS 'Quantity matched so far';
COMMENT ON COLUMN orders.status IS 'Current order status';
COMMENT ON COLUMN orders.created_at IS 'Submission time used for time priority in matching';

-- Made with Bob
