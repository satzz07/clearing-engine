package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// AccountHandler handles account-related HTTP requests
type AccountHandler struct {
	accountStore *store.AccountStore
	ledgerStore  *store.LedgerStore
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(accountStore *store.AccountStore, ledgerStore *store.LedgerStore) *AccountHandler {
	return &AccountHandler{
		accountStore: accountStore,
		ledgerStore:  ledgerStore,
	}
}

// CreateAccount handles POST /api/v1/accounts
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req models.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Validate balance
	if req.Balance.IsNegative() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Balance must be non-negative"})
		return
	}

	// Create account
	account, err := h.accountStore.Create(c.Request.Context(), req.Owner, req.Asset, req.Balance)
	if err != nil {
		if err == models.ErrAccountAlreadyExists {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// GetAccount handles GET /api/v1/accounts/:id
func (h *AccountHandler) GetAccount(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	account, err := h.accountStore.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == models.ErrAccountNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get account", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, account)
}

// GetAccountLedger handles GET /api/v1/accounts/:id/ledger
func (h *AccountHandler) GetAccountLedger(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	// Get pagination parameters
	page := 1
	limit := 50

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Get ledger entries
	result, err := h.ledgerStore.ListByAccount(c.Request.Context(), id, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get ledger entries", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// ListAccountsByOwner handles GET /api/v1/accounts?owner=:owner
func (h *AccountHandler) ListAccountsByOwner(c *gin.Context) {
	owner := c.Query("owner")
	if owner == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Owner parameter is required"})
		return
	}

	accounts, err := h.accountStore.ListByOwner(c.Request.Context(), owner)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list accounts", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"accounts": accounts, "count": len(accounts)})
}

// Made with Bob
