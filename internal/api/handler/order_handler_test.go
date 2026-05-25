package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/satzz07/clearing-engine/internal/api/handler"
	"github.com/satzz07/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

var _ = Describe("OrderHandler", func() {
	var (
		router             *gin.Engine
		mockOrderStore     *MockOrderStore
		mockTradeStore     *MockTradeStore
		mockMatchingEngine *MockMatchingEngine
		orderHandler       *handler.OrderHandler
	)

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)
		router = gin.New()

		mockOrderStore = NewMockOrderStore()
		mockTradeStore = NewMockTradeStore()
		mockMatchingEngine = NewMockMatchingEngine()
		orderHandler = handler.NewOrderHandler(mockOrderStore, mockTradeStore, mockMatchingEngine)
	})

	Describe("CreateOrder", func() {
		It("should create order successfully", func() {
			router.POST("/orders", orderHandler.CreateOrder)

			reqBody := models.CreateOrderRequest{
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideBuy,
				Type:      models.OrderTypeLimit,
				Price:     decimal.NewFromFloat(50000),
				Quantity:  decimal.NewFromFloat(1.0),
			}
			body, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusCreated))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response["symbol"]).To(Equal("BTC-USD"))
		})

		It("should return 400 for invalid request", func() {
			router.POST("/orders", orderHandler.CreateOrder)

			req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer([]byte("{invalid}")))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})

		It("should return 400 for invalid side", func() {
			router.POST("/orders", orderHandler.CreateOrder)

			reqBody := models.CreateOrderRequest{
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSide("invalid"),
				Type:      models.OrderTypeLimit,
				Price:     decimal.NewFromFloat(50000),
				Quantity:  decimal.NewFromFloat(1.0),
			}
			body, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})

		It("should return 400 for zero price", func() {
			router.POST("/orders", orderHandler.CreateOrder)

			reqBody := models.CreateOrderRequest{
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideBuy,
				Type:      models.OrderTypeLimit,
				Price:     decimal.Zero,
				Quantity:  decimal.NewFromFloat(1.0),
			}
			body, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Describe("GetOrder", func() {
		It("should get order successfully", func() {
			orderID := uuid.New()
			mockOrderStore.SetOrder(&models.Order{
				ID:        orderID,
				AccountID: uuid.New(),
				Symbol:    "BTC-USD",
				Side:      models.OrderSideBuy,
				Price:     decimal.NewFromFloat(50000),
				Quantity:  decimal.NewFromFloat(1.0),
				Status:    models.OrderStatusOpen,
			})

			router.GET("/orders/:id", orderHandler.GetOrder)

			req, _ := http.NewRequest("GET", "/orders/"+orderID.String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))
		})

		It("should return 400 for invalid UUID", func() {
			router.GET("/orders/:id", orderHandler.GetOrder)

			req, _ := http.NewRequest("GET", "/orders/invalid-uuid", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})

		It("should return 404 for non-existent order", func() {
			router.GET("/orders/:id", orderHandler.GetOrder)

			req, _ := http.NewRequest("GET", "/orders/"+uuid.New().String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusNotFound))
		})
	})

	Describe("CancelOrder", func() {
		It("should cancel order successfully", func() {
			orderID := uuid.New()
			mockOrderStore.SetOrder(&models.Order{
				ID:     orderID,
				Status: models.OrderStatusOpen,
			})

			router.DELETE("/orders/:id", orderHandler.CancelOrder)

			req, _ := http.NewRequest("DELETE", "/orders/"+orderID.String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))
		})

		It("should return 400 for invalid UUID", func() {
			router.DELETE("/orders/:id", orderHandler.CancelOrder)

			req, _ := http.NewRequest("DELETE", "/orders/invalid-uuid", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Describe("GetOrderBook", func() {
		It("should get order book successfully", func() {
			router.GET("/orderbook/:symbol", orderHandler.GetOrderBook)

			req, _ := http.NewRequest("GET", "/orderbook/BTC-USD", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response models.OrderBookDepth
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response.Symbol).To(Equal("BTC-USD"))
		})

		It("should return 400 for empty symbol", func() {
			router.GET("/orderbook/:symbol", orderHandler.GetOrderBook)

			req, _ := http.NewRequest("GET", "/orderbook/", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusNotFound)) // Gin returns 404 for missing param
		})
	})
})

// Mock OrderStore
type MockOrderStore struct {
	orders map[uuid.UUID]*models.Order
}

func NewMockOrderStore() *MockOrderStore {
	return &MockOrderStore{
		orders: make(map[uuid.UUID]*models.Order),
	}
}

func (m *MockOrderStore) SetOrder(order *models.Order) {
	m.orders[order.ID] = order
}

func (m *MockOrderStore) Create(ctx context.Context, order *models.Order) error {
	order.ID = uuid.New()
	m.orders[order.ID] = order
	return nil
}

func (m *MockOrderStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	order, exists := m.orders[id]
	if !exists {
		return nil, models.ErrOrderNotFound
	}
	return order, nil
}

func (m *MockOrderStore) ListByAccount(ctx context.Context, accountID uuid.UUID) ([]models.Order, error) {
	orders := make([]models.Order, 0)
	for _, order := range m.orders {
		if order.AccountID == accountID {
			orders = append(orders, *order)
		}
	}
	return orders, nil
}

// Mock TradeStore
type MockTradeStore struct {
	trades            map[uuid.UUID][]models.Trade
	tradesMap         map[uuid.UUID]*models.Trade
	tradeCount        int64
	pendingTradeCount int64
}

func NewMockTradeStore() *MockTradeStore {
	return &MockTradeStore{
		trades:    make(map[uuid.UUID][]models.Trade),
		tradesMap: make(map[uuid.UUID]*models.Trade),
	}
}

func (m *MockTradeStore) ListByOrder(ctx context.Context, orderID uuid.UUID) ([]models.Trade, error) {
	trades, exists := m.trades[orderID]
	if !exists {
		return []models.Trade{}, nil
	}
	return trades, nil
}

func (m *MockTradeStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Trade, error) {
	trade, exists := m.tradesMap[id]
	if !exists {
		return nil, models.ErrTradeNotFound
	}
	return trade, nil
}

func (m *MockTradeStore) GetTradeCount(ctx context.Context) (int64, error) {
	return m.tradeCount, nil
}

func (m *MockTradeStore) GetPendingTradeCount(ctx context.Context) (int64, error) {
	return m.pendingTradeCount, nil
}

func (m *MockTradeStore) ListBySymbol(ctx context.Context, symbol string, status *models.TradeStatus) ([]models.Trade, error) {
	result := make([]models.Trade, 0)
	for _, trade := range m.tradesMap {
		if trade.Symbol != symbol {
			continue
		}
		if status != nil && trade.Status != *status {
			continue
		}
		result = append(result, *trade)
	}
	return result, nil
}

func (m *MockTradeStore) GetPendingTrades(ctx context.Context) ([]models.Trade, error) {
	result := make([]models.Trade, 0)
	for _, trade := range m.tradesMap {
		if trade.Status == models.TradeStatusPending {
			result = append(result, *trade)
		}
	}
	return result, nil
}

// Mock MatchingEngine
type MockMatchingEngine struct{}

func NewMockMatchingEngine() *MockMatchingEngine {
	return &MockMatchingEngine{}
}

func (m *MockMatchingEngine) MatchOrder(ctx context.Context, order *models.Order) ([]models.Trade, error) {
	return []models.Trade{}, nil
}

func (m *MockMatchingEngine) CancelOrder(ctx context.Context, orderID uuid.UUID) error {
	return nil
}

func (m *MockMatchingEngine) GetOrderBookDepth(ctx context.Context, symbol string, levels int) (*models.OrderBookDepth, error) {
	return &models.OrderBookDepth{
		Symbol: symbol,
		Bids:   []models.PriceLevel{},
		Asks:   []models.PriceLevel{},
	}, nil
}

func (m *MockMatchingEngine) GetActiveOrderBookCount() int {
	return 0
}

// Made with Bob
