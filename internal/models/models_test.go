package models_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/satzz07/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

func TestModels(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Models Suite")
}

var _ = Describe("Models", func() {
	Describe("Order", func() {
		var order *models.Order

		BeforeEach(func() {
			order = &models.Order{
				ID:        uuid.New(),
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideBuy,
				Type:      models.OrderTypeLimit,
				Price:     decimal.NewFromFloat(50000),
				Quantity:  decimal.NewFromFloat(1.0),
				FilledQty: decimal.Zero,
				Status:    models.OrderStatusOpen,
				CreatedAt: time.Now(),
			}
		})

		Context("RemainingQuantity", func() {
			It("should return correct remaining quantity", func() {
				Expect(order.RemainingQuantity()).To(Equal(decimal.NewFromFloat(1.0)))
			})

			It("should return zero when fully filled", func() {
				order.FilledQty = decimal.NewFromFloat(1.0)
				Expect(order.RemainingQuantity().Equal(decimal.Zero)).To(BeTrue())
			})
		})

		Context("IsFilled", func() {
			It("should return false when not filled", func() {
				Expect(order.IsFilled()).To(BeFalse())
			})

			It("should return true when fully filled", func() {
				order.FilledQty = order.Quantity
				Expect(order.IsFilled()).To(BeTrue())
			})
		})

		Context("IsActive", func() {
			It("should return true for OPEN status", func() {
				order.Status = models.OrderStatusOpen
				Expect(order.IsActive()).To(BeTrue())
			})

			It("should return true for PARTIAL status", func() {
				order.Status = models.OrderStatusPartial
				Expect(order.IsActive()).To(BeTrue())
			})

			It("should return false for FILLED status", func() {
				order.Status = models.OrderStatusFilled
				Expect(order.IsActive()).To(BeFalse())
			})

			It("should return false for CANCELLED status", func() {
				order.Status = models.OrderStatusCancelled
				Expect(order.IsActive()).To(BeFalse())
			})
		})

		Context("UpdateFilledQuantity", func() {
			It("should update filled quantity and set PARTIAL status", func() {
				order.UpdateFilledQuantity(decimal.NewFromFloat(0.5))
				Expect(order.FilledQty).To(Equal(decimal.NewFromFloat(0.5)))
				Expect(order.Status).To(Equal(models.OrderStatusPartial))
			})

			It("should set FILLED status when fully filled", func() {
				order.UpdateFilledQuantity(decimal.NewFromFloat(1.0))
				Expect(order.FilledQty).To(Equal(decimal.NewFromFloat(1.0)))
				Expect(order.Status).To(Equal(models.OrderStatusFilled))
			})
		})
	})

	Describe("Trade", func() {
		var trade *models.Trade

		BeforeEach(func() {
			trade = &models.Trade{
				ID:          uuid.New(),
				BuyOrderID:  uuid.New(),
				SellOrderID: uuid.New(),
				Symbol:      "BTC-USD",
				Price:       decimal.NewFromFloat(50000),
				Quantity:    decimal.NewFromFloat(1.0),
				Status:      models.TradeStatusPending,
				ExecutedAt:  time.Now(),
			}
		})

		Context("TotalValue", func() {
			It("should calculate correct total value", func() {
				expectedValue := decimal.NewFromFloat(50000)
				Expect(trade.TotalValue()).To(Equal(expectedValue))
			})

			It("should handle fractional quantities", func() {
				trade.Quantity = decimal.NewFromFloat(0.5)
				expectedValue := decimal.NewFromFloat(25000)
				Expect(trade.TotalValue()).To(Equal(expectedValue))
			})
		})
	})

	Describe("CreateOrderRequest", func() {
		var req *models.CreateOrderRequest

		BeforeEach(func() {
			req = &models.CreateOrderRequest{
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideBuy,
				Type:      models.OrderTypeLimit,
				Price:     decimal.NewFromFloat(50000),
				Quantity:  decimal.NewFromFloat(1.0),
			}
		})

		Context("Validate", func() {
			It("should pass validation for valid request", func() {
				err := req.Validate()
				Expect(err).To(BeNil())
			})

			It("should fail for invalid side", func() {
				req.Side = models.OrderSide("invalid")
				err := req.Validate()
				Expect(err).To(Equal(models.ErrInvalidOrderSide))
			})

			It("should fail for invalid type", func() {
				req.Type = models.OrderType("invalid")
				err := req.Validate()
				Expect(err).To(Equal(models.ErrInvalidOrderType))
			})

			It("should fail for zero price", func() {
				req.Price = decimal.Zero
				err := req.Validate()
				Expect(err).To(Equal(models.ErrInvalidPrice))
			})

			It("should fail for negative price", func() {
				req.Price = decimal.NewFromFloat(-100)
				err := req.Validate()
				Expect(err).To(Equal(models.ErrInvalidPrice))
			})

			It("should fail for zero quantity", func() {
				req.Quantity = decimal.Zero
				err := req.Validate()
				Expect(err).To(Equal(models.ErrInvalidQuantity))
			})

			It("should fail for negative quantity", func() {
				req.Quantity = decimal.NewFromFloat(-1)
				err := req.Validate()
				Expect(err).To(Equal(models.ErrInvalidQuantity))
			})
		})
	})
})

// Made with Bob
