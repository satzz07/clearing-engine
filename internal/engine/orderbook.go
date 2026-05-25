package engine

import (
	"context"
	"fmt"
	"sync"

	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
	"github.com/shopspring/decimal"
)

// OrderBook represents an in-memory order book for a specific symbol
type OrderBook struct {
	symbol     string
	bids       []*models.Order // Buy orders sorted by price DESC, time ASC
	asks       []*models.Order // Sell orders sorted by price ASC, time ASC
	mu         sync.RWMutex
	orderStore *store.OrderStore
}

// NewOrderBook creates a new order book for a symbol
func NewOrderBook(symbol string, orderStore *store.OrderStore) *OrderBook {
	return &OrderBook{
		symbol:     symbol,
		bids:       make([]*models.Order, 0),
		asks:       make([]*models.Order, 0),
		orderStore: orderStore,
	}
}

// LoadFromDatabase loads active orders from the database
func (ob *OrderBook) LoadFromDatabase(ctx context.Context) error {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	// Load buy orders
	buyOrders, err := ob.orderStore.GetActiveOrdersBySymbolAndSide(ctx, ob.symbol, models.OrderSideBuy)
	if err != nil {
		return fmt.Errorf("failed to load buy orders: %w", err)
	}

	// Load sell orders
	sellOrders, err := ob.orderStore.GetActiveOrdersBySymbolAndSide(ctx, ob.symbol, models.OrderSideSell)
	if err != nil {
		return fmt.Errorf("failed to load sell orders: %w", err)
	}

	// Convert to pointers
	ob.bids = make([]*models.Order, len(buyOrders))
	for i := range buyOrders {
		ob.bids[i] = &buyOrders[i]
	}

	ob.asks = make([]*models.Order, len(sellOrders))
	for i := range sellOrders {
		ob.asks[i] = &sellOrders[i]
	}

	return nil
}

// AddOrder adds an order to the order book
func (ob *OrderBook) AddOrder(order *models.Order) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	if order.Side == models.OrderSideBuy {
		ob.bids = append(ob.bids, order)
		ob.sortBids()
	} else {
		ob.asks = append(ob.asks, order)
		ob.sortAsks()
	}
}

// RemoveOrder removes an order from the order book
func (ob *OrderBook) RemoveOrder(orderID string) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	// Remove from bids
	for i, order := range ob.bids {
		if order.ID.String() == orderID {
			ob.bids = append(ob.bids[:i], ob.bids[i+1:]...)
			return
		}
	}

	// Remove from asks
	for i, order := range ob.asks {
		if order.ID.String() == orderID {
			ob.asks = append(ob.asks[:i], ob.asks[i+1:]...)
			return
		}
	}
}

// GetBestBid returns the best bid (highest price)
func (ob *OrderBook) GetBestBid() *models.Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	if len(ob.bids) == 0 {
		return nil
	}
	return ob.bids[0]
}

// GetBestAsk returns the best ask (lowest price)
func (ob *OrderBook) GetBestAsk() *models.Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	if len(ob.asks) == 0 {
		return nil
	}
	return ob.asks[0]
}

// GetOppositeOrders returns orders on the opposite side for matching
func (ob *OrderBook) GetOppositeOrders(side models.OrderSide) []*models.Order {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	if side == models.OrderSideBuy {
		// For buy orders, we need sell orders
		return ob.asks
	}
	// For sell orders, we need buy orders
	return ob.bids
}

// GetDepth returns the current order book depth
func (ob *OrderBook) GetDepth(levels int) *models.OrderBookDepth {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	depth := &models.OrderBookDepth{
		Symbol: ob.symbol,
		Bids:   make([]models.PriceLevel, 0),
		Asks:   make([]models.PriceLevel, 0),
	}

	// Aggregate bids by price level
	bidPrices := make(map[string]*models.PriceLevel)
	for _, order := range ob.bids {
		priceStr := order.Price.String()
		if level, exists := bidPrices[priceStr]; exists {
			level.Quantity = level.Quantity.Add(order.RemainingQuantity())
			level.OrderCount++
		} else {
			bidPrices[priceStr] = &models.PriceLevel{
				Price:      order.Price,
				Quantity:   order.RemainingQuantity(),
				OrderCount: 1,
			}
		}
	}

	// Convert to slice and limit
	for _, level := range bidPrices {
		depth.Bids = append(depth.Bids, *level)
		if len(depth.Bids) >= levels {
			break
		}
	}

	// Aggregate asks by price level
	askPrices := make(map[string]*models.PriceLevel)
	for _, order := range ob.asks {
		priceStr := order.Price.String()
		if level, exists := askPrices[priceStr]; exists {
			level.Quantity = level.Quantity.Add(order.RemainingQuantity())
			level.OrderCount++
		} else {
			askPrices[priceStr] = &models.PriceLevel{
				Price:      order.Price,
				Quantity:   order.RemainingQuantity(),
				OrderCount: 1,
			}
		}
	}

	// Convert to slice and limit
	for _, level := range askPrices {
		depth.Asks = append(depth.Asks, *level)
		if len(depth.Asks) >= levels {
			break
		}
	}

	return depth
}

// sortBids sorts buy orders by price DESC (highest first), then by time ASC (oldest first)
func (ob *OrderBook) sortBids() {
	// Simple bubble sort for small arrays (can be optimized with better sorting)
	for i := 0; i < len(ob.bids)-1; i++ {
		for j := i + 1; j < len(ob.bids); j++ {
			// Sort by price DESC
			if ob.bids[i].Price.LessThan(ob.bids[j].Price) {
				ob.bids[i], ob.bids[j] = ob.bids[j], ob.bids[i]
			} else if ob.bids[i].Price.Equal(ob.bids[j].Price) {
				// If prices are equal, sort by time ASC
				if ob.bids[i].CreatedAt.After(ob.bids[j].CreatedAt) {
					ob.bids[i], ob.bids[j] = ob.bids[j], ob.bids[i]
				}
			}
		}
	}
}

// sortAsks sorts sell orders by price ASC (lowest first), then by time ASC (oldest first)
func (ob *OrderBook) sortAsks() {
	// Simple bubble sort for small arrays (can be optimized with better sorting)
	for i := 0; i < len(ob.asks)-1; i++ {
		for j := i + 1; j < len(ob.asks); j++ {
			// Sort by price ASC
			if ob.asks[i].Price.GreaterThan(ob.asks[j].Price) {
				ob.asks[i], ob.asks[j] = ob.asks[j], ob.asks[i]
			} else if ob.asks[i].Price.Equal(ob.asks[j].Price) {
				// If prices are equal, sort by time ASC
				if ob.asks[i].CreatedAt.After(ob.asks[j].CreatedAt) {
					ob.asks[i], ob.asks[j] = ob.asks[j], ob.asks[i]
				}
			}
		}
	}
}

// IsPriceCompatible checks if incoming order price is compatible with resting order
func IsPriceCompatible(incomingOrder, restingOrder *models.Order) bool {
	if incomingOrder.Side == models.OrderSideBuy {
		// Buy order: incoming price must be >= resting sell price
		return incomingOrder.Price.GreaterThanOrEqual(restingOrder.Price)
	}
	// Sell order: incoming price must be <= resting buy price
	return incomingOrder.Price.LessThanOrEqual(restingOrder.Price)
}

// Min returns the minimum of two decimal values
func Min(a, b decimal.Decimal) decimal.Decimal {
	if a.LessThan(b) {
		return a
	}
	return b
}

// Made with Bob
