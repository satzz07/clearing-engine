package models_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sathvikallundi/clearing-engine/internal/models"
)

var _ = Describe("Types", func() {
	Describe("OrderSide", func() {
		Context("IsValid", func() {
			It("should return true for buy", func() {
				side := models.OrderSideBuy
				Expect(side.IsValid()).To(BeTrue())
			})

			It("should return true for sell", func() {
				side := models.OrderSideSell
				Expect(side.IsValid()).To(BeTrue())
			})

			It("should return false for invalid side", func() {
				side := models.OrderSide("invalid")
				Expect(side.IsValid()).To(BeFalse())
			})
		})
	})

	Describe("OrderType", func() {
		Context("IsValid", func() {
			It("should return true for limit", func() {
				orderType := models.OrderTypeLimit
				Expect(orderType.IsValid()).To(BeTrue())
			})

			It("should return true for market", func() {
				orderType := models.OrderTypeMarket
				Expect(orderType.IsValid()).To(BeTrue())
			})

			It("should return false for invalid type", func() {
				orderType := models.OrderType("invalid")
				Expect(orderType.IsValid()).To(BeFalse())
			})
		})
	})

	Describe("OrderStatus", func() {
		Context("IsValid", func() {
			It("should return true for OPEN", func() {
				status := models.OrderStatusOpen
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return true for PARTIAL", func() {
				status := models.OrderStatusPartial
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return true for FILLED", func() {
				status := models.OrderStatusFilled
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return true for CANCELLED", func() {
				status := models.OrderStatusCancelled
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return false for invalid status", func() {
				status := models.OrderStatus("invalid")
				Expect(status.IsValid()).To(BeFalse())
			})
		})
	})

	Describe("TradeStatus", func() {
		Context("IsValid", func() {
			It("should return true for PENDING", func() {
				status := models.TradeStatusPending
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return true for SETTLED", func() {
				status := models.TradeStatusSettled
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return true for FAILED", func() {
				status := models.TradeStatusFailed
				Expect(status.IsValid()).To(BeTrue())
			})

			It("should return false for invalid status", func() {
				status := models.TradeStatus("invalid")
				Expect(status.IsValid()).To(BeFalse())
			})
		})
	})

	Describe("EntryType", func() {
		Context("IsValid", func() {
			It("should return true for DEBIT", func() {
				entryType := models.EntryTypeDebit
				Expect(entryType.IsValid()).To(BeTrue())
			})

			It("should return true for CREDIT", func() {
				entryType := models.EntryTypeCredit
				Expect(entryType.IsValid()).To(BeTrue())
			})

			It("should return false for invalid type", func() {
				entryType := models.EntryType("invalid")
				Expect(entryType.IsValid()).To(BeFalse())
			})
		})
	})
})

// Made with Bob
