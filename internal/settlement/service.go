package settlement

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/sathvikallundi/clearing-engine/internal/store"
	"github.com/shopspring/decimal"
)

// Service handles trade settlement operations
type Service struct {
	accountStore *store.AccountStore
	tradeStore   *store.TradeStore
	ledgerStore  *store.LedgerStore
	dbStore      *store.Store
}

// NewService creates a new settlement service
func NewService(
	accountStore *store.AccountStore,
	tradeStore *store.TradeStore,
	ledgerStore *store.LedgerStore,
	dbStore *store.Store,
) *Service {
	return &Service{
		accountStore: accountStore,
		tradeStore:   tradeStore,
		ledgerStore:  ledgerStore,
		dbStore:      dbStore,
	}
}

// SettlePendingTrades settles all pending trades
func (s *Service) SettlePendingTrades(ctx context.Context) (*models.SettlementResult, error) {
	startTime := time.Now()

	// Fetch all pending trades
	pendingTrades, err := s.tradeStore.GetPendingTrades(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pending trades: %w", err)
	}

	if len(pendingTrades) == 0 {
		return &models.SettlementResult{
			SettledCount:         0,
			FailedCount:          0,
			LedgerEntriesWritten: 0,
			ProcessedAt:          startTime,
		}, nil
	}

	log.Printf("Starting settlement for %d pending trades", len(pendingTrades))

	settledCount := 0
	failedCount := 0
	ledgerEntriesWritten := 0

	// Process each trade
	for _, trade := range pendingTrades {
		err := s.SettleTrade(ctx, &trade)
		if err != nil {
			log.Printf("Failed to settle trade %s: %v", trade.ID, err)
			failedCount++

			// Mark trade as failed
			tx, txErr := s.dbStore.BeginTx(ctx)
			if txErr == nil {
				s.tradeStore.UpdateStatus(ctx, tx, trade.ID, models.TradeStatusFailed)
				tx.Commit(ctx)
			}
			continue
		}

		settledCount++
		ledgerEntriesWritten += 4 // Each trade produces 4 ledger entries
		log.Printf("Successfully settled trade %s", trade.ID)
	}

	result := &models.SettlementResult{
		SettledCount:         settledCount,
		FailedCount:          failedCount,
		LedgerEntriesWritten: ledgerEntriesWritten,
		ProcessedAt:          startTime,
	}

	log.Printf("Settlement completed: %d settled, %d failed, %d ledger entries written",
		settledCount, failedCount, ledgerEntriesWritten)

	return result, nil
}

// SettleTrade settles a single trade using double-entry bookkeeping
func (s *Service) SettleTrade(ctx context.Context, trade *models.Trade) error {
	// Start transaction
	tx, err := s.dbStore.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Parse symbol to get assets
	baseAsset, quoteAsset := parseSymbol(trade.Symbol)
	tradeValue := trade.TotalValue()

	// Get buyer and seller account IDs from orders
	// Note: In a real system, we'd fetch the orders to get account IDs
	// For now, we'll use the order IDs as account IDs (simplified)
	buyerAccountID := trade.BuyOrderID
	sellerAccountID := trade.SellOrderID

	// Create 4 ledger entries for double-entry bookkeeping
	entries := []models.LedgerEntry{
		// 1. Debit seller's base asset (seller loses base asset)
		{
			TradeID:   trade.ID,
			AccountID: sellerAccountID,
			EntryType: models.EntryTypeDebit,
			Asset:     baseAsset,
			Amount:    trade.Quantity,
		},
		// 2. Credit buyer's base asset (buyer gains base asset)
		{
			TradeID:   trade.ID,
			AccountID: buyerAccountID,
			EntryType: models.EntryTypeCredit,
			Asset:     baseAsset,
			Amount:    trade.Quantity,
		},
		// 3. Debit buyer's quote asset (buyer pays quote asset)
		{
			TradeID:   trade.ID,
			AccountID: buyerAccountID,
			EntryType: models.EntryTypeDebit,
			Asset:     quoteAsset,
			Amount:    tradeValue,
		},
		// 4. Credit seller's quote asset (seller receives quote asset)
		{
			TradeID:   trade.ID,
			AccountID: sellerAccountID,
			EntryType: models.EntryTypeCredit,
			Asset:     quoteAsset,
			Amount:    tradeValue,
		},
	}

	// Process each ledger entry
	for _, entry := range entries {
		// Get current balance with row lock
		currentBalance, err := s.accountStore.GetBalanceForUpdate(ctx, tx, entry.AccountID)
		if err != nil {
			return fmt.Errorf("failed to get balance for account %s: %w", entry.AccountID, err)
		}

		// Calculate new balance
		var newBalance decimal.Decimal
		if entry.EntryType == models.EntryTypeDebit {
			newBalance = currentBalance.Sub(entry.Amount)
		} else {
			newBalance = currentBalance.Add(entry.Amount)
		}

		// Validate balance (no negative balances allowed)
		if newBalance.LessThan(decimal.Zero) {
			return fmt.Errorf("insufficient balance for account %s: current=%s, required=%s",
				entry.AccountID, currentBalance, entry.Amount)
		}

		// Set balance snapshots
		entry.BalanceBefore = currentBalance
		entry.BalanceAfter = newBalance

		// Create ledger entry
		if err := s.ledgerStore.Create(ctx, tx, &entry); err != nil {
			return fmt.Errorf("failed to create ledger entry: %w", err)
		}

		// Update account balance
		if err := s.accountStore.UpdateBalance(ctx, tx, entry.AccountID, newBalance); err != nil {
			return fmt.Errorf("failed to update account balance: %w", err)
		}
	}

	// Verify double-entry invariant (debits = credits)
	if err := s.verifyDoubleEntryInvariant(entries); err != nil {
		return fmt.Errorf("double-entry invariant violation: %w", err)
	}

	// Mark trade as settled
	if err := s.tradeStore.UpdateStatus(ctx, tx, trade.ID, models.TradeStatusSettled); err != nil {
		return fmt.Errorf("failed to update trade status: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// SettleTradeByID settles a specific trade by ID
func (s *Service) SettleTradeByID(ctx context.Context, tradeID uuid.UUID) error {
	trade, err := s.tradeStore.GetByID(ctx, tradeID)
	if err != nil {
		return fmt.Errorf("failed to get trade: %w", err)
	}

	if trade.Status != models.TradeStatusPending {
		return fmt.Errorf("trade is not pending: status=%s", trade.Status)
	}

	return s.SettleTrade(ctx, trade)
}

// GetSettlementDetails retrieves settlement details for a trade
func (s *Service) GetSettlementDetails(ctx context.Context, tradeID uuid.UUID) (*models.TradeWithDetails, error) {
	trade, err := s.tradeStore.GetByID(ctx, tradeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get trade: %w", err)
	}

	// Get ledger entries
	entries, err := s.ledgerStore.ListByTrade(ctx, tradeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entries: %w", err)
	}

	// Create response with trade and entries
	result := &models.TradeWithDetails{
		Trade: *trade,
	}

	// Note: In a complete implementation, we'd also fetch the buy and sell orders
	// and include them in the response

	log.Printf("Retrieved settlement details for trade %s: %d ledger entries", tradeID, len(entries))

	return result, nil
}

// verifyDoubleEntryInvariant verifies that total debits equal total credits
func (s *Service) verifyDoubleEntryInvariant(entries []models.LedgerEntry) error {
	totalDebits := decimal.Zero
	totalCredits := decimal.Zero

	for _, entry := range entries {
		if entry.EntryType == models.EntryTypeDebit {
			totalDebits = totalDebits.Add(entry.Amount)
		} else {
			totalCredits = totalCredits.Add(entry.Amount)
		}
	}

	if !totalDebits.Equal(totalCredits) {
		return fmt.Errorf("debits (%s) do not equal credits (%s)", totalDebits, totalCredits)
	}

	return nil
}

// parseSymbol parses a trading symbol into base and quote assets
func parseSymbol(symbol string) (baseAsset, quoteAsset string) {
	for i := 0; i < len(symbol); i++ {
		if symbol[i] == '-' {
			return symbol[:i], symbol[i+1:]
		}
	}
	return symbol, "USD"
}

// Made with Bob
