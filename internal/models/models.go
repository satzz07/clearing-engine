package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Account represents a user account holding a specific asset
type Account struct {
	ID        uuid.UUID       `json:"id" db:"id"`
	Owner     string          `json:"owner" db:"owner"`
	Asset     string          `json:"asset" db:"asset"`
	Balance   decimal.Decimal `json:"balance" db:"balance"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
}

// Order represents a buy or sell order in the system
type Order struct {
	ID        uuid.UUID       `json:"id" db:"id"`
	AccountID uuid.UUID       `json:"account_id" db:"account_id"`
	Symbol    string          `json:"symbol" db:"symbol"`
	Side      OrderSide       `json:"side" db:"side"`
	Type      OrderType       `json:"type" db:"type"`
	Price     decimal.Decimal `json:"price" db:"price"`
	Quantity  decimal.Decimal `json:"quantity" db:"quantity"`
	FilledQty decimal.Decimal `json:"filled_qty" db:"filled_qty"`
	Status    OrderStatus     `json:"status" db:"status"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
}

// RemainingQuantity returns the unfilled quantity of the order
func (o *Order) RemainingQuantity() decimal.Decimal {
	return o.Quantity.Sub(o.FilledQty)
}

// IsFilled checks if the order is completely filled
func (o *Order) IsFilled() bool {
	return o.FilledQty.Equal(o.Quantity)
}

// IsActive checks if the order can still be matched
func (o *Order) IsActive() bool {
	return o.Status == OrderStatusOpen || o.Status == OrderStatusPartial
}

// UpdateFilledQuantity updates the filled quantity and status
func (o *Order) UpdateFilledQuantity(qty decimal.Decimal) {
	o.FilledQty = o.FilledQty.Add(qty)

	if o.IsFilled() {
		o.Status = OrderStatusFilled
	} else if o.FilledQty.GreaterThan(decimal.Zero) {
		o.Status = OrderStatusPartial
	}
}

// Trade represents a matched trade between two orders
type Trade struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	BuyOrderID  uuid.UUID       `json:"buy_order_id" db:"buy_order_id"`
	SellOrderID uuid.UUID       `json:"sell_order_id" db:"sell_order_id"`
	Symbol      string          `json:"symbol" db:"symbol"`
	Price       decimal.Decimal `json:"price" db:"price"`
	Quantity    decimal.Decimal `json:"quantity" db:"quantity"`
	Status      TradeStatus     `json:"status" db:"status"`
	ExecutedAt  time.Time       `json:"executed_at" db:"executed_at"`
	SettledAt   *time.Time      `json:"settled_at,omitempty" db:"settled_at"`
}

// TotalValue returns the total value of the trade (price * quantity)
func (t *Trade) TotalValue() decimal.Decimal {
	return t.Price.Mul(t.Quantity)
}

// LedgerEntry represents a single entry in the double-entry ledger
type LedgerEntry struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	TradeID       uuid.UUID       `json:"trade_id" db:"trade_id"`
	AccountID     uuid.UUID       `json:"account_id" db:"account_id"`
	EntryType     EntryType       `json:"entry_type" db:"entry_type"`
	Asset         string          `json:"asset" db:"asset"`
	Amount        decimal.Decimal `json:"amount" db:"amount"`
	BalanceBefore decimal.Decimal `json:"balance_before" db:"balance_before"`
	BalanceAfter  decimal.Decimal `json:"balance_after" db:"balance_after"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

// CreateAccountRequest represents the request to create a new account
type CreateAccountRequest struct {
	Owner   string          `json:"owner" binding:"required,min=1,max=100"`
	Asset   string          `json:"asset" binding:"required,min=1,max=20"`
	Balance decimal.Decimal `json:"balance" binding:"required"`
}

// CreateOrderRequest represents the request to create a new order
type CreateOrderRequest struct {
	AccountID uuid.UUID       `json:"account_id" binding:"required"`
	Symbol    string          `json:"symbol" binding:"required,min=1,max=20"`
	Side      OrderSide       `json:"side" binding:"required"`
	Type      OrderType       `json:"type" binding:"required"`
	Price     decimal.Decimal `json:"price" binding:"required"`
	Quantity  decimal.Decimal `json:"quantity" binding:"required"`
}

// Validate validates the create order request
func (r *CreateOrderRequest) Validate() error {
	if !r.Side.IsValid() {
		return ErrInvalidOrderSide
	}
	if !r.Type.IsValid() {
		return ErrInvalidOrderType
	}
	if r.Price.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidPrice
	}
	if r.Quantity.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidQuantity
	}
	return nil
}

// OrderBookDepth represents the current state of the order book
type OrderBookDepth struct {
	Symbol string       `json:"symbol"`
	Bids   []PriceLevel `json:"bids"`
	Asks   []PriceLevel `json:"asks"`
}

// PriceLevel represents aggregated orders at a specific price
type PriceLevel struct {
	Price      decimal.Decimal `json:"price"`
	Quantity   decimal.Decimal `json:"quantity"`
	OrderCount int             `json:"order_count"`
}

// SettlementResult represents the result of a settlement operation
type SettlementResult struct {
	SettledCount         int       `json:"settled_count"`
	FailedCount          int       `json:"failed_count"`
	LedgerEntriesWritten int       `json:"ledger_entries_written"`
	ProcessedAt          time.Time `json:"processed_at"`
}

// HealthStatus represents the health status of the system
type HealthStatus struct {
	Status   string    `json:"status"`
	Database string    `json:"database"`
	Uptime   string    `json:"uptime"`
	Time     time.Time `json:"time"`
}

// MetricsResponse represents system metrics
type MetricsResponse struct {
	OrdersTotal      int64   `json:"orders_total"`
	TradesTotal      int64   `json:"trades_total"`
	PendingTrades    int64   `json:"pending_trades"`
	SettlementLagMs  float64 `json:"settlement_lag_ms"`
	ActiveOrderBooks int     `json:"active_order_books"`
}

// PaginatedLedgerResponse represents paginated ledger entries
type PaginatedLedgerResponse struct {
	Entries []LedgerEntry `json:"entries"`
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	Limit   int           `json:"limit"`
}

// TradeWithDetails represents a trade with associated order details
type TradeWithDetails struct {
	Trade
	BuyOrder  *Order `json:"buy_order,omitempty"`
	SellOrder *Order `json:"sell_order,omitempty"`
}

// Made with Bob
