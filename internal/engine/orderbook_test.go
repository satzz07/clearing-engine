package engine_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sathvikallundi/clearing-engine/internal/engine"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

func TestEngine(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Engine Suite")
}

var _ = Describe("OrderBook", func() {
	var (
		orderBook *engine.OrderBook
		order1    *models.Order
		order2    *models.Order
	)

	BeforeEach(func() {
		orderBook = engine.NewOrderBook("BTC-USD", nil)

		order1 = &models.Order{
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

		order2 = &models.Order{
			ID:        uuid.New(),
			AccountID: uuid.New(),
			Symbol:    "BTC-USD",
			Side:      models.OrderSideSell,
			Type:      models.OrderTypeLimit,
			Price:     decimal.NewFromFloat(51000),
			Quantity:  decimal.NewFromFloat(0.5),
			FilledQty: decimal.Zero,
			Status:    models.OrderStatusOpen,
			CreatedAt: time.Now().Add(1 * time.Second),
		}
	})

	Describe("AddOrder", func() {
		Context("when adding buy orders", func() {
			It("should add order to bids", func() {
				orderBook.AddOrder(order1)
				bestBid := orderBook.GetBestBid()
				Expect(bestBid).NotTo(BeNil())
				Expect(bestBid.ID).To(Equal(order1.ID))
			})

			It("should maintain price-time priority", func() {
				order3 := &models.Order{
					ID:        uuid.New(),
					AccountID: uuid.New(),
					Symbol:    "BTC-USD",
					Side:      models.OrderSideBuy,
					Type:      models.OrderTypeLimit,
					Price:     decimal.NewFromFloat(51000), // Higher price
					Quantity:  decimal.NewFromFloat(1.0),
					FilledQty: decimal.Zero,
					Status:    models.OrderStatusOpen,
					CreatedAt: time.Now().Add(2 * time.Second),
				}

				orderBook.AddOrder(order1)
				orderBook.AddOrder(order3)

				bestBid := orderBook.GetBestBid()
				Expect(bestBid.ID).To(Equal(order3.ID)) // Higher price should be first
			})
		})

		Context("when adding sell orders", func() {
			It("should add order to asks", func() {
				orderBook.AddOrder(order2)
				bestAsk := orderBook.GetBestAsk()
				Expect(bestAsk).NotTo(BeNil())
				Expect(bestAsk.ID).To(Equal(order2.ID))
			})
		})
	})

	Describe("RemoveOrder", func() {
		It("should remove order from bids", func() {
			orderBook.AddOrder(order1)
			orderBook.RemoveOrder(order1.ID.String())
			bestBid := orderBook.GetBestBid()
			Expect(bestBid).To(BeNil())
		})

		It("should remove order from asks", func() {
			orderBook.AddOrder(order2)
			orderBook.RemoveOrder(order2.ID.String())
			bestAsk := orderBook.GetBestAsk()
			Expect(bestAsk).To(BeNil())
		})
	})

	Describe("GetBestBid", func() {
		It("should return nil when no bids", func() {
			bestBid := orderBook.GetBestBid()
			Expect(bestBid).To(BeNil())
		})

		It("should return highest price bid", func() {
			order3 := &models.Order{
				ID:        uuid.New(),
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideBuy,
				Type:      models.OrderTypeLimit,
				Price:     decimal.NewFromFloat(49000),
				Quantity:  decimal.NewFromFloat(1.0),
				FilledQty: decimal.Zero,
				Status:    models.OrderStatusOpen,
				CreatedAt: time.Now(),
			}

			orderBook.AddOrder(order1) // 50000
			orderBook.AddOrder(order3) // 49000

			bestBid := orderBook.GetBestBid()
			Expect(bestBid.Price).To(Equal(decimal.NewFromFloat(50000)))
		})
	})

	Describe("GetBestAsk", func() {
		It("should return nil when no asks", func() {
			bestAsk := orderBook.GetBestAsk()
			Expect(bestAsk).To(BeNil())
		})

		It("should return lowest price ask", func() {
			order3 := &models.Order{
				ID:        uuid.New(),
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideSell,
				Type:      models.OrderTypeLimit,
				Price:     decimal.NewFromFloat(52000),
				Quantity:  decimal.NewFromFloat(1.0),
				FilledQty: decimal.Zero,
				Status:    models.OrderStatusOpen,
				CreatedAt: time.Now(),
			}

			orderBook.AddOrder(order2) // 51000
			orderBook.AddOrder(order3) // 52000

			bestAsk := orderBook.GetBestAsk()
			Expect(bestAsk.Price).To(Equal(decimal.NewFromFloat(51000)))
		})
	})

	Describe("GetOppositeOrders", func() {
		BeforeEach(func() {
			orderBook.AddOrder(order1) // Buy
			orderBook.AddOrder(order2) // Sell
		})

		It("should return asks for buy side", func() {
			oppositeOrders := orderBook.GetOppositeOrders(models.OrderSideBuy)
			Expect(len(oppositeOrders)).To(Equal(1))
			Expect(oppositeOrders[0].Side).To(Equal(models.OrderSideSell))
		})

		It("should return bids for sell side", func() {
			oppositeOrders := orderBook.GetOppositeOrders(models.OrderSideSell)
			Expect(len(oppositeOrders)).To(Equal(1))
			Expect(oppositeOrders[0].Side).To(Equal(models.OrderSideBuy))
		})
	})

	Describe("IsPriceCompatible", func() {
		It("should return true when buy price >= sell price", func() {
			buyOrder := &models.Order{
				Side:  models.OrderSideBuy,
				Price: decimal.NewFromFloat(50000),
			}
			sellOrder := &models.Order{
				Side:  models.OrderSideSell,
				Price: decimal.NewFromFloat(49000),
			}
			Expect(engine.IsPriceCompatible(buyOrder, sellOrder)).To(BeTrue())
		})

		It("should return false when buy price < sell price", func() {
			buyOrder := &models.Order{
				Side:  models.OrderSideBuy,
				Price: decimal.NewFromFloat(48000),
			}
			sellOrder := &models.Order{
				Side:  models.OrderSideSell,
				Price: decimal.NewFromFloat(49000),
			}
			Expect(engine.IsPriceCompatible(buyOrder, sellOrder)).To(BeFalse())
		})

		It("should return true when sell price <= buy price", func() {
			sellOrder := &models.Order{
				Side:  models.OrderSideSell,
				Price: decimal.NewFromFloat(49000),
			}
			buyOrder := &models.Order{
				Side:  models.OrderSideBuy,
				Price: decimal.NewFromFloat(50000),
			}
			Expect(engine.IsPriceCompatible(sellOrder, buyOrder)).To(BeTrue())
		})
	})

	Describe("Min", func() {
		It("should return smaller value", func() {
			a := decimal.NewFromFloat(10)
			b := decimal.NewFromFloat(20)
			Expect(engine.Min(a, b)).To(Equal(a))
		})

		It("should return first value when equal", func() {
			a := decimal.NewFromFloat(10)
			b := decimal.NewFromFloat(10)
			Expect(engine.Min(a, b)).To(Equal(a))
		})
	})
})

// Made with Bob
