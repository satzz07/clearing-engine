package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// TradeHandler handles trade-related HTTP requests
type TradeHandler struct {
	tradeStore *store.TradeStore
}

// NewTradeHandler creates a new trade handler
func NewTradeHandler(tradeStore *store.TradeStore) *TradeHandler {
	return &TradeHandler{
		tradeStore: tradeStore,
	}
}

// ListTrades handles GET /api/v1/trades
func (h *TradeHandler) ListTrades(c *gin.Context) {
	symbol := c.Query("symbol")
	statusStr := c.Query("status")

	var status *models.TradeStatus
	if statusStr != "" {
		s := models.TradeStatus(statusStr)
		if s.IsValid() {
			status = &s
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status parameter"})
			return
		}
	}

	var trades []models.Trade
	var err error

	if symbol != "" {
		trades, err = h.tradeStore.ListBySymbol(c.Request.Context(), symbol, status)
	} else {
		// If no symbol specified, get pending trades
		if status == nil || *status == models.TradeStatusPending {
			trades, err = h.tradeStore.GetPendingTrades(c.Request.Context())
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Symbol parameter is required when filtering by non-pending status"})
			return
		}
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list trades", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"trades": trades, "count": len(trades)})
}

// GetTrade handles GET /api/v1/trades/:id
func (h *TradeHandler) GetTrade(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid trade ID"})
		return
	}

	trade, err := h.tradeStore.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == models.ErrTradeNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trade", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trade)
}

// Made with Bob
