package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/satzz07/clearing-engine/internal/models"
)

// TradeStore handles trade-related database operations
type TradeStore struct {
	store *Store
}

// NewTradeStore creates a new trade store
func NewTradeStore(store *Store) *TradeStore {
	return &TradeStore{store: store}
}

// Create creates a new trade
func (ts *TradeStore) Create(ctx context.Context, tx pgx.Tx, trade *models.Trade) error {
	query := `
		INSERT INTO trades (buy_order_id, sell_order_id, symbol, price, quantity, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, executed_at
	`

	err := tx.QueryRow(
		ctx, query,
		trade.BuyOrderID,
		trade.SellOrderID,
		trade.Symbol,
		trade.Price,
		trade.Quantity,
		trade.Status,
	).Scan(&trade.ID, &trade.ExecutedAt)

	if err != nil {
		return fmt.Errorf("failed to create trade: %w", err)
	}

	return nil
}

// GetByID retrieves a trade by ID
func (ts *TradeStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Trade, error) {
	query := `
		SELECT id, buy_order_id, sell_order_id, symbol, price, quantity, status, executed_at, settled_at
		FROM trades
		WHERE id = $1
	`

	var trade models.Trade
	err := ts.store.pool.QueryRow(ctx, query, id).Scan(
		&trade.ID,
		&trade.BuyOrderID,
		&trade.SellOrderID,
		&trade.Symbol,
		&trade.Price,
		&trade.Quantity,
		&trade.Status,
		&trade.ExecutedAt,
		&trade.SettledAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrTradeNotFound
		}
		return nil, fmt.Errorf("failed to get trade: %w", err)
	}

	return &trade, nil
}

// GetPendingTrades retrieves all trades with PENDING status
func (ts *TradeStore) GetPendingTrades(ctx context.Context) ([]models.Trade, error) {
	query := `
		SELECT id, buy_order_id, sell_order_id, symbol, price, quantity, status, executed_at, settled_at
		FROM trades
		WHERE status = 'PENDING'
		ORDER BY executed_at ASC
	`

	rows, err := ts.store.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending trades: %w", err)
	}
	defer rows.Close()

	var trades []models.Trade
	for rows.Next() {
		var trade models.Trade
		err := rows.Scan(
			&trade.ID,
			&trade.BuyOrderID,
			&trade.SellOrderID,
			&trade.Symbol,
			&trade.Price,
			&trade.Quantity,
			&trade.Status,
			&trade.ExecutedAt,
			&trade.SettledAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan trade: %w", err)
		}
		trades = append(trades, trade)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating trades: %w", err)
	}

	return trades, nil
}

// UpdateStatus updates the status of a trade
func (ts *TradeStore) UpdateStatus(ctx context.Context, tx pgx.Tx, tradeID uuid.UUID, status models.TradeStatus) error {
	now := time.Now()
	query := `
		UPDATE trades
		SET status = $1, settled_at = $2
		WHERE id = $3
	`

	var result pgconn.CommandTag
	var err error

	if tx != nil {
		result, err = tx.Exec(ctx, query, status, now, tradeID)
	} else {
		result, err = ts.store.pool.Exec(ctx, query, status, now, tradeID)
	}

	if err != nil {
		return fmt.Errorf("failed to update trade status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return models.ErrTradeNotFound
	}

	return nil
}

// ListBySymbol retrieves trades for a specific symbol
func (ts *TradeStore) ListBySymbol(ctx context.Context, symbol string, status *models.TradeStatus) ([]models.Trade, error) {
	var query string
	var args []interface{}

	if status != nil {
		query = `
			SELECT id, buy_order_id, sell_order_id, symbol, price, quantity, status, executed_at, settled_at
			FROM trades
			WHERE symbol = $1 AND status = $2
			ORDER BY executed_at DESC
		`
		args = []interface{}{symbol, *status}
	} else {
		query = `
			SELECT id, buy_order_id, sell_order_id, symbol, price, quantity, status, executed_at, settled_at
			FROM trades
			WHERE symbol = $1
			ORDER BY executed_at DESC
		`
		args = []interface{}{symbol}
	}

	rows, err := ts.store.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list trades: %w", err)
	}
	defer rows.Close()

	var trades []models.Trade
	for rows.Next() {
		var trade models.Trade
		err := rows.Scan(
			&trade.ID,
			&trade.BuyOrderID,
			&trade.SellOrderID,
			&trade.Symbol,
			&trade.Price,
			&trade.Quantity,
			&trade.Status,
			&trade.ExecutedAt,
			&trade.SettledAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan trade: %w", err)
		}
		trades = append(trades, trade)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating trades: %w", err)
	}

	return trades, nil
}

// ListByOrder retrieves all trades for a specific order
func (ts *TradeStore) ListByOrder(ctx context.Context, orderID uuid.UUID) ([]models.Trade, error) {
	query := `
		SELECT id, buy_order_id, sell_order_id, symbol, price, quantity, status, executed_at, settled_at
		FROM trades
		WHERE buy_order_id = $1 OR sell_order_id = $1
		ORDER BY executed_at DESC
	`

	rows, err := ts.store.pool.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to list trades by order: %w", err)
	}
	defer rows.Close()

	var trades []models.Trade
	for rows.Next() {
		var trade models.Trade
		err := rows.Scan(
			&trade.ID,
			&trade.BuyOrderID,
			&trade.SellOrderID,
			&trade.Symbol,
			&trade.Price,
			&trade.Quantity,
			&trade.Status,
			&trade.ExecutedAt,
			&trade.SettledAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan trade: %w", err)
		}
		trades = append(trades, trade)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating trades: %w", err)
	}

	return trades, nil
}

// GetTradeCount returns the total number of trades
func (ts *TradeStore) GetTradeCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM trades`

	var count int64
	err := ts.store.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get trade count: %w", err)
	}

	return count, nil
}

// GetPendingTradeCount returns the number of pending trades
func (ts *TradeStore) GetPendingTradeCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM trades WHERE status = 'PENDING'`

	var count int64
	err := ts.store.pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get pending trade count: %w", err)
	}

	return count, nil
}

// Made with Bob
