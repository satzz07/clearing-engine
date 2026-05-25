package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/settlement"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// SettlementHandler handles settlement-related HTTP requests
type SettlementHandler struct {
	settlementService *settlement.Service
	tradeStore        *store.TradeStore
	ledgerStore       *store.LedgerStore
	orderStore        *store.OrderStore
}

// NewSettlementHandler creates a new settlement handler
func NewSettlementHandler(
	settlementService *settlement.Service,
	tradeStore *store.TradeStore,
	ledgerStore *store.LedgerStore,
	orderStore *store.OrderStore,
) *SettlementHandler {
	return &SettlementHandler{
		settlementService: settlementService,
		tradeStore:        tradeStore,
		ledgerStore:       ledgerStore,
		orderStore:        orderStore,
	}
}

// RunSettlement handles POST /api/v1/settlement/run
func (h *SettlementHandler) RunSettlement(c *gin.Context) {
	startTime := time.Now()

	// Run settlement for all pending trades
	result, err := h.settlementService.SettlePendingTrades(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Settlement failed",
			"details": err.Error(),
		})
		return
	}

	// Calculate processing time
	processingTime := time.Since(startTime).Milliseconds()

	response := gin.H{
		"settled_count":          result.SettledCount,
		"failed_count":           result.FailedCount,
		"ledger_entries_written": result.LedgerEntriesWritten,
		"processed_at":           result.ProcessedAt,
		"processing_time_ms":     processingTime,
	}

	c.JSON(http.StatusOK, response)
}

// GetSettlementDetails handles GET /api/v1/settlement/:trade_id
func (h *SettlementHandler) GetSettlementDetails(c *gin.Context) {
	idStr := c.Param("trade_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid trade ID"})
		return
	}

	// Get trade
	trade, err := h.tradeStore.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == models.ErrTradeNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trade", "details": err.Error()})
		return
	}

	// Get ledger entries for this trade
	ledgerEntries, err := h.ledgerStore.ListByTrade(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get ledger entries", "details": err.Error()})
		return
	}

	// Get buy and sell orders
	buyOrder, err := h.orderStore.GetByID(c.Request.Context(), trade.BuyOrderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get buy order", "details": err.Error()})
		return
	}

	sellOrder, err := h.orderStore.GetByID(c.Request.Context(), trade.SellOrderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get sell order", "details": err.Error()})
		return
	}

	response := gin.H{
		"trade":          trade,
		"buy_order":      buyOrder,
		"sell_order":     sellOrder,
		"ledger_entries": ledgerEntries,
	}

	c.JSON(http.StatusOK, response)
}

// SettleTradeByID handles POST /api/v1/settlement/trade/:trade_id
func (h *SettlementHandler) SettleTradeByID(c *gin.Context) {
	idStr := c.Param("trade_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid trade ID"})
		return
	}

	// Settle the specific trade
	if err := h.settlementService.SettleTradeByID(c.Request.Context(), id); err != nil {
		if err == models.ErrTradeNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to settle trade", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"trade_id": id,
		"status":   "settled",
		"message":  "Trade settled successfully",
	})
}

// GetSettlementStats handles GET /api/v1/settlement/stats
func (h *SettlementHandler) GetSettlementStats(c *gin.Context) {
	ctx := c.Request.Context()

	// Get trade counts
	totalTrades, err := h.tradeStore.GetTradeCount(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trade count", "details": err.Error()})
		return
	}

	pendingTrades, err := h.tradeStore.GetPendingTradeCount(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get pending trade count", "details": err.Error()})
		return
	}

	settledTrades := totalTrades - pendingTrades

	response := gin.H{
		"total_trades":   totalTrades,
		"settled_trades": settledTrades,
		"pending_trades": pendingTrades,
		"settlement_rate": func() float64 {
			if totalTrades == 0 {
				return 0
			}
			return float64(settledTrades) / float64(totalTrades) * 100
		}(),
	}

	c.JSON(http.StatusOK, response)
}

// Made with Bob
