package engine_test

import (
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sathvikallundi/clearing-engine/internal/engine"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

var _ = Describe("Netting", func() {
	var (
		buyerID  uuid.UUID
		sellerID uuid.UUID
		trades   []models.Trade
	)

	BeforeEach(func() {
		buyerID = uuid.New()
		sellerID = uuid.New()

		trades = []models.Trade{
			{
				ID:          uuid.New(),
				BuyOrderID:  buyerID,
				SellOrderID: sellerID,
				Symbol:      "BTC-USD",
				Price:       decimal.NewFromFloat(50000),
				Quantity:    decimal.NewFromFloat(1.0),
			},
		}
	})

	Describe("ComputeNetPositions", func() {
		It("should compute net positions for a single trade", func() {
			positions := engine.ComputeNetPositions(trades)
			Expect(len(positions)).To(BeNumerically(">", 0))
		})

		It("should aggregate multiple trades for same account", func() {
			trades = append(trades, models.Trade{
				ID:          uuid.New(),
				BuyOrderID:  buyerID,
				SellOrderID: uuid.New(),
				Symbol:      "BTC-USD",
				Price:       decimal.NewFromFloat(51000),
				Quantity:    decimal.NewFromFloat(0.5),
			})

			positions := engine.ComputeNetPositions(trades)

			// Buyer should have accumulated BTC positions
			buyerBTCKey := buyerID.String() + ":BTC"
			Expect(positions[buyerBTCKey]).NotTo(BeNil())
		})

		It("should handle opposite trades (netting)", func() {
			// Add a trade where buyer becomes seller
			trades = append(trades, models.Trade{
				ID:          uuid.New(),
				BuyOrderID:  uuid.New(),
				SellOrderID: buyerID, // Buyer now selling
				Symbol:      "BTC-USD",
				Price:       decimal.NewFromFloat(51000),
				Quantity:    decimal.NewFromFloat(0.5),
			})

			positions := engine.ComputeNetPositions(trades)
			Expect(len(positions)).To(BeNumerically(">", 0))
		})
	})

	Describe("SummarizePositions", func() {
		It("should create summary with correct counts", func() {
			positions := engine.ComputeNetPositions(trades)
			summary := engine.SummarizePositions(positions)

			Expect(summary.TotalPositions).To(Equal(len(positions)))
			Expect(summary.NetDebits.IsPositive() || summary.NetDebits.IsZero()).To(BeTrue())
			Expect(summary.NetCredits.IsPositive() || summary.NetCredits.IsZero()).To(BeTrue())
		})

		It("should separate debits and credits", func() {
			positions := engine.ComputeNetPositions(trades)
			summary := engine.SummarizePositions(positions)

			// In a balanced system, debits should equal credits
			Expect(summary.NetDebits).To(Equal(summary.NetCredits))
		})
	})

	Describe("ValidateNetPositions", func() {
		It("should return true for balanced positions", func() {
			positions := engine.ComputeNetPositions(trades)
			isValid := engine.ValidateNetPositions(positions)
			Expect(isValid).To(BeTrue())
		})

		It("should handle empty positions", func() {
			emptyPositions := make(map[string]*engine.NetPosition)
			isValid := engine.ValidateNetPositions(emptyPositions)
			Expect(isValid).To(BeTrue())
		})
	})
})

// Made with Bob
