package settlement

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

// LedgerEntryBuilder helps build ledger entries for a trade
type LedgerEntryBuilder struct {
	tradeID         uuid.UUID
	buyerAccountID  uuid.UUID
	sellerAccountID uuid.UUID
	baseAsset       string
	quoteAsset      string
	quantity        decimal.Decimal
	price           decimal.Decimal
}

// NewLedgerEntryBuilder creates a new ledger entry builder
func NewLedgerEntryBuilder(
	tradeID uuid.UUID,
	buyerAccountID uuid.UUID,
	sellerAccountID uuid.UUID,
	symbol string,
	quantity decimal.Decimal,
	price decimal.Decimal,
) *LedgerEntryBuilder {
	baseAsset, quoteAsset := parseSymbol(symbol)

	return &LedgerEntryBuilder{
		tradeID:         tradeID,
		buyerAccountID:  buyerAccountID,
		sellerAccountID: sellerAccountID,
		baseAsset:       baseAsset,
		quoteAsset:      quoteAsset,
		quantity:        quantity,
		price:           price,
	}
}

// Build creates the 4 ledger entries for a trade
func (b *LedgerEntryBuilder) Build() []models.LedgerEntry {
	tradeValue := b.quantity.Mul(b.price)

	return []models.LedgerEntry{
		// 1. Seller loses base asset (DEBIT)
		{
			TradeID:   b.tradeID,
			AccountID: b.sellerAccountID,
			EntryType: models.EntryTypeDebit,
			Asset:     b.baseAsset,
			Amount:    b.quantity,
		},
		// 2. Buyer gains base asset (CREDIT)
		{
			TradeID:   b.tradeID,
			AccountID: b.buyerAccountID,
			EntryType: models.EntryTypeCredit,
			Asset:     b.baseAsset,
			Amount:    b.quantity,
		},
		// 3. Buyer loses quote asset (DEBIT)
		{
			TradeID:   b.tradeID,
			AccountID: b.buyerAccountID,
			EntryType: models.EntryTypeDebit,
			Asset:     b.quoteAsset,
			Amount:    tradeValue,
		},
		// 4. Seller gains quote asset (CREDIT)
		{
			TradeID:   b.tradeID,
			AccountID: b.sellerAccountID,
			EntryType: models.EntryTypeCredit,
			Asset:     b.quoteAsset,
			Amount:    tradeValue,
		},
	}
}

// ValidateLedgerEntries validates a set of ledger entries
func ValidateLedgerEntries(entries []models.LedgerEntry) error {
	if len(entries) != 4 {
		return fmt.Errorf("expected 4 ledger entries, got %d", len(entries))
	}

	totalDebits := decimal.Zero
	totalCredits := decimal.Zero
	debitCount := 0
	creditCount := 0

	for _, entry := range entries {
		if entry.Amount.LessThanOrEqual(decimal.Zero) {
			return fmt.Errorf("ledger entry amount must be positive: %s", entry.Amount)
		}

		if entry.EntryType == models.EntryTypeDebit {
			totalDebits = totalDebits.Add(entry.Amount)
			debitCount++
		} else if entry.EntryType == models.EntryTypeCredit {
			totalCredits = totalCredits.Add(entry.Amount)
			creditCount++
		} else {
			return fmt.Errorf("invalid entry type: %s", entry.EntryType)
		}
	}

	if debitCount != 2 || creditCount != 2 {
		return fmt.Errorf("expected 2 debits and 2 credits, got %d debits and %d credits", debitCount, creditCount)
	}

	if !totalDebits.Equal(totalCredits) {
		return fmt.Errorf("debits (%s) do not equal credits (%s)", totalDebits, totalCredits)
	}

	return nil
}

// BalanceChange represents a balance change for reconciliation
type BalanceChange struct {
	AccountID     uuid.UUID
	Asset         string
	BalanceBefore decimal.Decimal
	BalanceAfter  decimal.Decimal
	Change        decimal.Decimal
}

// ReconcileBalances reconciles account balances from ledger entries
func ReconcileBalances(ctx context.Context, entries []models.LedgerEntry) ([]BalanceChange, error) {
	changes := make(map[string]*BalanceChange)

	for _, entry := range entries {
		key := entry.AccountID.String() + ":" + entry.Asset

		if change, exists := changes[key]; exists {
			// Update existing change
			if entry.EntryType == models.EntryTypeDebit {
				change.Change = change.Change.Sub(entry.Amount)
			} else {
				change.Change = change.Change.Add(entry.Amount)
			}
			change.BalanceAfter = entry.BalanceAfter
		} else {
			// Create new change
			var changeAmount decimal.Decimal
			if entry.EntryType == models.EntryTypeDebit {
				changeAmount = entry.Amount.Neg()
			} else {
				changeAmount = entry.Amount
			}

			changes[key] = &BalanceChange{
				AccountID:     entry.AccountID,
				Asset:         entry.Asset,
				BalanceBefore: entry.BalanceBefore,
				BalanceAfter:  entry.BalanceAfter,
				Change:        changeAmount,
			}
		}
	}

	// Convert map to slice
	result := make([]BalanceChange, 0, len(changes))
	for _, change := range changes {
		result = append(result, *change)
	}

	return result, nil
}

// AuditTrail represents an audit trail entry
type AuditTrail struct {
	TradeID       uuid.UUID
	Timestamp     string
	Action        string
	Details       string
	LedgerEntries int
}

// CreateAuditTrail creates an audit trail for a settlement
func CreateAuditTrail(trade *models.Trade, entries []models.LedgerEntry) *AuditTrail {
	return &AuditTrail{
		TradeID:       trade.ID,
		Timestamp:     trade.ExecutedAt.Format("2006-01-02 15:04:05"),
		Action:        "SETTLEMENT",
		Details:       fmt.Sprintf("Settled trade %s: %s %s at %s", trade.ID, trade.Quantity, trade.Symbol, trade.Price),
		LedgerEntries: len(entries),
	}
}

// Made with Bob
