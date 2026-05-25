package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/engine"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// OrderHandler handles order-related HTTP requests
type OrderHandler struct {
	orderStore     *store.OrderStore
	tradeStore     *store.TradeStore
	matchingEngine *engine.MatchingEngine
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(
	orderStore *store.OrderStore,
	tradeStore *store.TradeStore,
	matchingEngine *engine.MatchingEngine,
) *OrderHandler {
	return &OrderHandler{
		orderStore:     orderStore,
		tradeStore:     tradeStore,
		matchingEngine: matchingEngine,
	}
}

// CreateOrder handles POST /api/v1/orders
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Validate request
	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create order object
	order := &models.Order{
		AccountID: req.AccountID,
		Symbol:    req.Symbol,
		Side:      req.Side,
		Type:      req.Type,
		Price:     req.Price,
		Quantity:  req.Quantity,
		FilledQty: req.Price.Zero(),
		Status:    models.OrderStatusOpen,
	}

	// Persist order to database
	if err := h.orderStore.Create(c.Request.Context(), order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order", "details": err.Error()})
		return
	}

	// Attempt to match the order
	trades, err := h.matchingEngine.MatchOrder(c.Request.Context(), order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to match order", "details": err.Error()})
		return
	}

	// Return order with match results
	response := gin.H{
		"id":         order.ID,
		"account_id": order.AccountID,
		"symbol":     order.Symbol,
		"side":       order.Side,
		"type":       order.Type,
		"price":      order.Price,
		"quantity":   order.Quantity,
		"filled_qty": order.FilledQty,
		"status":     order.Status,
		"created_at": order.CreatedAt,
		"trades":     trades,
	}

	c.JSON(http.StatusCreated, response)
}

// GetOrder handles GET /api/v1/orders/:id
func (h *OrderHandler) GetOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	order, err := h.orderStore.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == models.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get order", "details": err.Error()})
		return
	}

	// Get trades for this order
	trades, err := h.tradeStore.ListByOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trades", "details": err.Error()})
		return
	}

	response := gin.H{
		"id":         order.ID,
		"account_id": order.AccountID,
		"symbol":     order.Symbol,
		"side":       order.Side,
		"type":       order.Type,
		"price":      order.Price,
		"quantity":   order.Quantity,
		"filled_qty": order.FilledQty,
		"status":     order.Status,
		"created_at": order.CreatedAt,
		"trades":     trades,
	}

	c.JSON(http.StatusOK, response)
}

// CancelOrder handles DELETE /api/v1/orders/:id
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	// Cancel order through matching engine
	if err := h.matchingEngine.CancelOrder(c.Request.Context(), id); err != nil {
		if err == models.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err == models.ErrOrderNotCancellable {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel order", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":     id,
		"status": models.OrderStatusCancelled,
	})
}

// GetOrderBook handles GET /api/v1/orderbook/:symbol
func (h *OrderHandler) GetOrderBook(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Symbol is required"})
		return
	}

	// Get order book depth (default 10 levels)
	levels := 10
	depth, err := h.matchingEngine.GetOrderBookDepth(c.Request.Context(), symbol, levels)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get order book", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, depth)
}

// ListOrdersByAccount handles GET /api/v1/orders?account_id=:account_id
func (h *OrderHandler) ListOrdersByAccount(c *gin.Context) {
	accountIDStr := c.Query("account_id")
	if accountIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "account_id parameter is required"})
		return
	}

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	orders, err := h.orderStore.ListByAccount(c.Request.Context(), accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list orders", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders, "count": len(orders)})
}

// Made with Bob
