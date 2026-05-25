package engine

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// MatchingEngine handles order matching across multiple symbols
type MatchingEngine struct {
	orderBooks map[string]*OrderBook
	mu         sync.RWMutex
	orderStore *store.OrderStore
	tradeStore *store.TradeStore
	dbStore    *store.Store
}

// NewMatchingEngine creates a new matching engine
func NewMatchingEngine(orderStore *store.OrderStore, tradeStore *store.TradeStore, dbStore *store.Store) *MatchingEngine {
	return &MatchingEngine{
		orderBooks: make(map[string]*OrderBook),
		orderStore: orderStore,
		tradeStore: tradeStore,
		dbStore:    dbStore,
	}
}

// GetOrCreateOrderBook gets or creates an order book for a symbol
func (me *MatchingEngine) GetOrCreateOrderBook(ctx context.Context, symbol string) (*OrderBook, error) {
	me.mu.Lock()
	defer me.mu.Unlock()

	if ob, exists := me.orderBooks[symbol]; exists {
		return ob, nil
	}

	// Create new order book
	ob := NewOrderBook(symbol, me.orderStore)

	// Load existing orders from database
	if err := ob.LoadFromDatabase(ctx); err != nil {
		return nil, fmt.Errorf("failed to load order book: %w", err)
	}

	me.orderBooks[symbol] = ob
	return ob, nil
}

// GetOrderBook returns an existing order book for a symbol
func (me *MatchingEngine) GetOrderBook(symbol string) (*OrderBook, error) {
	me.mu.RLock()
	defer me.mu.RUnlock()

	ob, exists := me.orderBooks[symbol]
	if !exists {
		return nil, fmt.Errorf("order book not found for symbol: %s", symbol)
	}

	return ob, nil
}

// MatchOrder matches an incoming order against the order book
func (me *MatchingEngine) MatchOrder(ctx context.Context, incomingOrder *models.Order) ([]models.Trade, error) {
	// Get or create order book for the symbol
	orderBook, err := me.GetOrCreateOrderBook(ctx, incomingOrder.Symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get order book: %w", err)
	}

	trades := make([]models.Trade, 0)

	// Get opposite side orders
	oppositeOrders := orderBook.GetOppositeOrders(incomingOrder.Side)

	// Start a transaction for atomic matching
	tx, err := me.dbStore.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Match against opposite orders
	for _, restingOrder := range oppositeOrders {
		// Check if incoming order is fully filled
		if incomingOrder.IsFilled() {
			break
		}

		// Check if resting order is still active
		if !restingOrder.IsActive() {
			continue
		}

		// Check price compatibility
		if !IsPriceCompatible(incomingOrder, restingOrder) {
			break // No more compatible orders
		}

		// Calculate match quantity
		matchQty := Min(incomingOrder.RemainingQuantity(), restingOrder.RemainingQuantity())

		// Create trade using maker price (resting order price)
		trade := models.Trade{
			Symbol:   incomingOrder.Symbol,
			Price:    restingOrder.Price, // Maker price
			Quantity: matchQty,
			Status:   models.TradeStatusPending,
		}

		// Set buy and sell order IDs based on sides
		if incomingOrder.Side == models.OrderSideBuy {
			trade.BuyOrderID = incomingOrder.ID
			trade.SellOrderID = restingOrder.ID
		} else {
			trade.BuyOrderID = restingOrder.ID
			trade.SellOrderID = incomingOrder.ID
		}

		// Create trade in database
		if err := me.tradeStore.Create(ctx, tx, &trade); err != nil {
			return nil, fmt.Errorf("failed to create trade: %w", err)
		}

		// Update filled quantities
		incomingOrder.UpdateFilledQuantity(matchQty)
		restingOrder.UpdateFilledQuantity(matchQty)

		// Update orders in database
		if err := me.orderStore.UpdateFilledQuantity(ctx, tx, incomingOrder.ID, incomingOrder.FilledQty, incomingOrder.Status); err != nil {
			return nil, fmt.Errorf("failed to update incoming order: %w", err)
		}

		if err := me.orderStore.UpdateFilledQuantity(ctx, tx, restingOrder.ID, restingOrder.FilledQty, restingOrder.Status); err != nil {
			return nil, fmt.Errorf("failed to update resting order: %w", err)
		}

		// Remove resting order from book if fully filled
		if restingOrder.IsFilled() {
			orderBook.RemoveOrder(restingOrder.ID.String())
		}

		trades = append(trades, trade)

		log.Printf("Trade created: %s matched %s at price %s for quantity %s",
			trade.ID, incomingOrder.Symbol, trade.Price, trade.Quantity)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Add incoming order to book if not fully filled
	if !incomingOrder.IsFilled() {
		orderBook.AddOrder(incomingOrder)
	}

	return trades, nil
}

// CancelOrder cancels an order and removes it from the order book
func (me *MatchingEngine) CancelOrder(ctx context.Context, orderID uuid.UUID) error {
	// Get order from database
	order, err := me.orderStore.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to get order: %w", err)
	}

	// Check if order can be cancelled
	if !order.IsActive() {
		return models.ErrOrderNotCancellable
	}

	// Cancel in database
	if err := me.orderStore.Cancel(ctx, orderID); err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	// Remove from order book
	orderBook, err := me.GetOrderBook(order.Symbol)
	if err != nil {
		// Order book might not be loaded yet, which is fine
		return nil
	}

	orderBook.RemoveOrder(orderID.String())

	log.Printf("Order cancelled: %s", orderID)

	return nil
}

// GetOrderBookDepth returns the order book depth for a symbol
func (me *MatchingEngine) GetOrderBookDepth(ctx context.Context, symbol string, levels int) (*models.OrderBookDepth, error) {
	orderBook, err := me.GetOrCreateOrderBook(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get order book: %w", err)
	}

	return orderBook.GetDepth(levels), nil
}

// GetActiveOrderBookCount returns the number of active order books
func (me *MatchingEngine) GetActiveOrderBookCount() int {
	me.mu.RLock()
	defer me.mu.RUnlock()
	return len(me.orderBooks)
}

// Made with Bob
