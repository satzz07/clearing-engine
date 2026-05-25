package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/satzz07/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

// OrderStore handles order-related database operations
type OrderStore struct {
	store *Store
}

// NewOrderStore creates a new order store
func NewOrderStore(store *Store) *OrderStore {
	return &OrderStore{store: store}
}

// Create creates a new order
func (os *OrderStore) Create(ctx context.Context, order *models.Order) error {
	query := `
		INSERT INTO orders (account_id, symbol, side, type, price, quantity, filled_qty, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`

	err := os.store.pool.QueryRow(
		ctx, query,
		order.AccountID,
		order.Symbol,
		order.Side,
		order.Type,
		order.Price,
		order.Quantity,
		order.FilledQty,
		order.Status,
	).Scan(&order.ID, &order.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

// GetByID retrieves an order by ID
func (os *OrderStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	query := `
		SELECT id, account_id, symbol, side, type, price, quantity, filled_qty, status, created_at
		FROM orders
		WHERE id = $1
	`

	var order models.Order
	err := os.store.pool.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.AccountID,
		&order.Symbol,
		&order.Side,
		&order.Type,
		&order.Price,
		&order.Quantity,
		&order.FilledQty,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return &order, nil
}

// UpdateFilledQuantity updates the filled quantity and status of an order
func (os *OrderStore) UpdateFilledQuantity(ctx context.Context, tx pgx.Tx, orderID uuid.UUID, filledQty decimal.Decimal, status models.OrderStatus) error {
	query := `
		UPDATE orders
		SET filled_qty = $1, status = $2
		WHERE id = $3
	`

	var result pgconn.CommandTag
	var err error

	if tx != nil {
		result, err = tx.Exec(ctx, query, filledQty, status, orderID)
	} else {
		result, err = os.store.pool.Exec(ctx, query, filledQty, status, orderID)
	}

	if err != nil {
		return fmt.Errorf("failed to update order filled quantity: %w", err)
	}

	if result.RowsAffected() == 0 {
		return models.ErrOrderNotFound
	}

	return nil
}

// Cancel cancels an order
func (os *OrderStore) Cancel(ctx context.Context, orderID uuid.UUID) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2 AND status IN ('OPEN', 'PARTIAL')
	`

	result, err := os.store.pool.Exec(ctx, query, models.OrderStatusCancelled, orderID)
	if err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	if result.RowsAffected() == 0 {
		return models.ErrOrderNotCancellable
	}

	return nil
}

// GetActiveOrdersBySymbolAndSide retrieves active orders for matching
func (os *OrderStore) GetActiveOrdersBySymbolAndSide(ctx context.Context, symbol string, side models.OrderSide) ([]models.Order, error) {
	query := `
		SELECT id, account_id, symbol, side, type, price, quantity, filled_qty, status, created_at
		FROM orders
		WHERE symbol = $1 AND side = $2 AND status IN ('OPEN', 'PARTIAL')
		ORDER BY price, created_at
	`

	// For buy orders, we want highest price first (DESC)
	// For sell orders, we want lowest price first (ASC)
	if side == models.OrderSideBuy {
		query = `
			SELECT id, account_id, symbol, side, type, price, quantity, filled_qty, status, created_at
			FROM orders
			WHERE symbol = $1 AND side = $2 AND status IN ('OPEN', 'PARTIAL')
			ORDER BY price DESC, created_at ASC
		`
	} else {
		query = `
			SELECT id, account_id, symbol, side, type, price, quantity, filled_qty, status, created_at
			FROM orders
			WHERE symbol = $1 AND side = $2 AND status IN ('OPEN', 'PARTIAL')
			ORDER BY price ASC, created_at ASC
		`
	}

	rows, err := os.store.pool.Query(ctx, query, symbol, side)
	if err != nil {
		return nil, fmt.Errorf("failed to get active orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.AccountID,
			&order.Symbol,
			&order.Side,
			&order.Type,
			&order.Price,
			&order.Quantity,
			&order.FilledQty,
			&order.Status,
			&order.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating orders: %w", err)
	}

	return orders, nil
}

// ListByAccount retrieves all orders for a specific account
func (os *OrderStore) ListByAccount(ctx context.Context, accountID uuid.UUID) ([]models.Order, error) {
	query := `
		SELECT id, account_id, symbol, side, type, price, quantity, filled_qty, status, created_at
		FROM orders
		WHERE account_id = $1
		ORDER BY created_at DESC
	`

	rows, err := os.store.pool.Query(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.AccountID,
			&order.Symbol,
			&order.Side,
			&order.Type,
			&order.Price,
			&order.Quantity,
			&order.FilledQty,
			&order.Status,
			&order.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating orders: %w", err)
	}

	return orders, nil
}

// GetOrderBookDepth retrieves aggregated order book depth for a symbol
func (os *OrderStore) GetOrderBookDepth(ctx context.Context, symbol string, limit int) (*models.OrderBookDepth, error) {
	// Get bids (buy orders)
	bidsQuery := `
		SELECT price, SUM(quantity - filled_qty) as total_quantity, COUNT(*) as order_count
		FROM orders
		WHERE symbol = $1 AND side = 'buy' AND status IN ('OPEN', 'PARTIAL')
		GROUP BY price
		ORDER BY price DESC
		LIMIT $2
	`

	bidsRows, err := os.store.pool.Query(ctx, bidsQuery, symbol, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get bids: %w", err)
	}
	defer bidsRows.Close()

	var bids []models.PriceLevel
	for bidsRows.Next() {
		var level models.PriceLevel
		err := bidsRows.Scan(&level.Price, &level.Quantity, &level.OrderCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bid: %w", err)
		}
		bids = append(bids, level)
	}

	// Get asks (sell orders)
	asksQuery := `
		SELECT price, SUM(quantity - filled_qty) as total_quantity, COUNT(*) as order_count
		FROM orders
		WHERE symbol = $1 AND side = 'sell' AND status IN ('OPEN', 'PARTIAL')
		GROUP BY price
		ORDER BY price ASC
		LIMIT $2
	`

	asksRows, err := os.store.pool.Query(ctx, asksQuery, symbol, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get asks: %w", err)
	}
	defer asksRows.Close()

	var asks []models.PriceLevel
	for asksRows.Next() {
		var level models.PriceLevel
		err := asksRows.Scan(&level.Price, &level.Quantity, &level.OrderCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ask: %w", err)
		}
		asks = append(asks, level)
	}

	return &models.OrderBookDepth{
		Symbol: symbol,
		Bids:   bids,
		Asks:   asks,
	}, nil
}

// Made with Bob
