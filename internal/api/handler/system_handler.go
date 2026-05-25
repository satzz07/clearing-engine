package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sathvikallundi/clearing-engine/internal/engine"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// SystemHandler handles system-related HTTP requests
type SystemHandler struct {
	dbStore        *store.Store
	orderStore     *store.OrderStore
	tradeStore     *store.TradeStore
	matchingEngine *engine.MatchingEngine
	startTime      time.Time
}

// NewSystemHandler creates a new system handler
func NewSystemHandler(
	dbStore *store.Store,
	orderStore *store.OrderStore,
	tradeStore *store.TradeStore,
	matchingEngine *engine.MatchingEngine,
) *SystemHandler {
	return &SystemHandler{
		dbStore:        dbStore,
		orderStore:     orderStore,
		tradeStore:     tradeStore,
		matchingEngine: matchingEngine,
		startTime:      time.Now(),
	}
}

// Health handles GET /health
func (h *SystemHandler) Health(c *gin.Context) {
	ctx := c.Request.Context()

	// Check database health
	dbStatus := "ok"
	if err := h.dbStore.Health(ctx); err != nil {
		dbStatus = "error: " + err.Error()
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "unhealthy",
			"database": dbStatus,
			"uptime":   time.Since(h.startTime).String(),
			"time":     time.Now(),
		})
		return
	}

	response := models.HealthStatus{
		Status:   "ok",
		Database: dbStatus,
		Uptime:   time.Since(h.startTime).String(),
		Time:     time.Now(),
	}

	c.JSON(http.StatusOK, response)
}

// Metrics handles GET /metrics
func (h *SystemHandler) Metrics(c *gin.Context) {
	ctx := c.Request.Context()

	// Get order count
	// Note: This is a simplified version. In production, you'd want to cache these counts
	// or use a more efficient counting mechanism
	ordersTotal := int64(0)
	tradesTotal := int64(0)
	pendingTrades := int64(0)

	// Get trade counts
	if count, err := h.tradeStore.GetTradeCount(ctx); err == nil {
		tradesTotal = count
	}

	if count, err := h.tradeStore.GetPendingTradeCount(ctx); err == nil {
		pendingTrades = count
	}

	// Calculate settlement lag (average time between trade execution and settlement)
	settlementLagMs := 0.0
	if tradesTotal > 0 {
		// This is a placeholder - in production, you'd calculate actual lag
		settlementLagMs = 100.0
	}

	// Get active order book count
	activeOrderBooks := h.matchingEngine.GetActiveOrderBookCount()

	response := models.MetricsResponse{
		OrdersTotal:      ordersTotal,
		TradesTotal:      tradesTotal,
		PendingTrades:    pendingTrades,
		SettlementLagMs:  settlementLagMs,
		ActiveOrderBooks: activeOrderBooks,
	}

	c.JSON(http.StatusOK, response)
}

// DatabaseStats handles GET /api/v1/system/db-stats
func (h *SystemHandler) DatabaseStats(c *gin.Context) {
	stats := h.dbStore.Stats()

	response := gin.H{
		"acquired_connections":   stats.AcquiredConns(),
		"idle_connections":       stats.IdleConns(),
		"max_connections":        stats.MaxConns(),
		"total_connections":      stats.TotalConns(),
		"new_connections_count":  stats.NewConnsCount(),
		"max_lifetime_destroyed": stats.MaxLifetimeDestroyCount(),
		"max_idle_destroyed":     stats.MaxIdleDestroyCount(),
	}

	c.JSON(http.StatusOK, response)
}

// Ping handles GET /ping
func (h *SystemHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
		"time":    time.Now(),
	})
}

// Made with Bob
