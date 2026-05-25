-- Create custom enum type for trade status
CREATE TYPE trade_status AS ENUM ('PENDING', 'SETTLED', 'FAILED');

-- Create trades table
CREATE TABLE IF NOT EXISTS trades (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    buy_order_id UUID NOT NULL REFERENCES orders(id),
    sell_order_id UUID NOT NULL REFERENCES orders(id),
    symbol VARCHAR(20) NOT NULL,
    price NUMERIC(30,8) NOT NULL,
    quantity NUMERIC(30,8) NOT NULL CHECK (quantity > 0),
    status trade_status NOT NULL DEFAULT 'PENDING',
    executed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    settled_at TIMESTAMPTZ
);

-- Create indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_trades_status ON trades(status);
CREATE INDEX IF NOT EXISTS idx_trades_symbol ON trades(symbol);
CREATE INDEX IF NOT EXISTS idx_trades_buy_order_id ON trades(buy_order_id);
CREATE INDEX IF NOT EXISTS idx_trades_sell_order_id ON trades(sell_order_id);
CREATE INDEX IF NOT EXISTS idx_trades_executed_at ON trades(executed_at);

-- Add comments for documentation
COMMENT ON TABLE trades IS 'Matched trades between buy and sell orders';
COMMENT ON COLUMN trades.price IS 'Execution price (resting order price - maker price)';
COMMENT ON COLUMN trades.quantity IS 'Matched quantity';
COMMENT ON COLUMN trades.status IS 'Settlement status: PENDING, SETTLED, or FAILED';
COMMENT ON COLUMN trades.executed_at IS 'Match execution timestamp';
COMMENT ON COLUMN trades.settled_at IS 'Settlement completion timestamp';

-- Made with Bob
