package engine

import (
	"github.com/google/uuid"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

// NetPosition represents the net position for an account and asset
type NetPosition struct {
	AccountID uuid.UUID
	Asset     string
	NetAmount decimal.Decimal // Positive = credit, Negative = debit
}

// ComputeNetPositions calculates net positions from a list of trades
// This aggregates all movements for each account-asset pair
func ComputeNetPositions(trades []models.Trade) map[string]*NetPosition {
	positions := make(map[string]*NetPosition)

	for _, trade := range trades {
		// Parse symbol to get base and quote assets
		// Assuming symbol format is "BASE-QUOTE" (e.g., "BTC-USD")
		baseAsset, quoteAsset := parseSymbol(trade.Symbol)

		// Calculate trade value
		tradeValue := trade.TotalValue()

		// For buy order account (buyer)
		buyKey := accountAssetKey(trade.BuyOrderID, baseAsset)
		if pos, exists := positions[buyKey]; exists {
			pos.NetAmount = pos.NetAmount.Add(trade.Quantity) // Buyer receives base asset
		} else {
			positions[buyKey] = &NetPosition{
				AccountID: trade.BuyOrderID,
				Asset:     baseAsset,
				NetAmount: trade.Quantity,
			}
		}

		// Buyer pays quote asset
		buyQuoteKey := accountAssetKey(trade.BuyOrderID, quoteAsset)
		if pos, exists := positions[buyQuoteKey]; exists {
			pos.NetAmount = pos.NetAmount.Sub(tradeValue) // Buyer pays quote asset
		} else {
			positions[buyQuoteKey] = &NetPosition{
				AccountID: trade.BuyOrderID,
				Asset:     quoteAsset,
				NetAmount: tradeValue.Neg(),
			}
		}

		// For sell order account (seller)
		sellKey := accountAssetKey(trade.SellOrderID, baseAsset)
		if pos, exists := positions[sellKey]; exists {
			pos.NetAmount = pos.NetAmount.Sub(trade.Quantity) // Seller gives base asset
		} else {
			positions[sellKey] = &NetPosition{
				AccountID: trade.SellOrderID,
				Asset:     baseAsset,
				NetAmount: trade.Quantity.Neg(),
			}
		}

		// Seller receives quote asset
		sellQuoteKey := accountAssetKey(trade.SellOrderID, quoteAsset)
		if pos, exists := positions[sellQuoteKey]; exists {
			pos.NetAmount = pos.NetAmount.Add(tradeValue) // Seller receives quote asset
		} else {
			positions[sellQuoteKey] = &NetPosition{
				AccountID: trade.SellOrderID,
				Asset:     quoteAsset,
				NetAmount: tradeValue,
			}
		}
	}

	return positions
}

// parseSymbol parses a trading symbol into base and quote assets
// Example: "BTC-USD" -> ("BTC", "USD")
func parseSymbol(symbol string) (baseAsset, quoteAsset string) {
	// Simple parsing - assumes format "BASE-QUOTE"
	for i := 0; i < len(symbol); i++ {
		if symbol[i] == '-' {
			return symbol[:i], symbol[i+1:]
		}
	}
	// Fallback if no separator found
	return symbol, "USD"
}

// accountAssetKey creates a unique key for account-asset pair
func accountAssetKey(accountID uuid.UUID, asset string) string {
	return accountID.String() + ":" + asset
}

// PositionSummary represents a summary of net positions
type PositionSummary struct {
	TotalPositions int
	NetDebits      decimal.Decimal
	NetCredits     decimal.Decimal
}

// SummarizePositions creates a summary of net positions
func SummarizePositions(positions map[string]*NetPosition) *PositionSummary {
	summary := &PositionSummary{
		TotalPositions: len(positions),
		NetDebits:      decimal.Zero,
		NetCredits:     decimal.Zero,
	}

	for _, pos := range positions {
		if pos.NetAmount.IsNegative() {
			summary.NetDebits = summary.NetDebits.Add(pos.NetAmount.Abs())
		} else if pos.NetAmount.IsPositive() {
			summary.NetCredits = summary.NetCredits.Add(pos.NetAmount)
		}
	}

	return summary
}

// ValidateNetPositions validates that net positions are balanced
// In a properly functioning system, total debits should equal total credits
func ValidateNetPositions(positions map[string]*NetPosition) bool {
	summary := SummarizePositions(positions)

	// Allow small tolerance for floating point precision
	tolerance := decimal.NewFromFloat(0.00000001)
	diff := summary.NetDebits.Sub(summary.NetCredits).Abs()

	return diff.LessThanOrEqual(tolerance)
}

// Made with Bob
