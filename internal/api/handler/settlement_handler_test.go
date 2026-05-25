package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/sathvikallundi/clearing-engine/internal/api/handler"
	"github.com/sathvikallundi/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

var _ = Describe("SettlementHandler", func() {
	var (
		router                *gin.Engine
		mockSettlementService *MockSettlementService
		mockTradeStore        *MockTradeStore
		mockLedgerStore       *MockLedgerStore
		mockOrderStore        *MockOrderStore
		settlementHandler     *handler.SettlementHandler
	)

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)
		router = gin.New()

		mockSettlementService = NewMockSettlementService()
		mockTradeStore = NewMockTradeStore()
		mockLedgerStore = NewMockLedgerStore()
		mockOrderStore = NewMockOrderStore()
		settlementHandler = handler.NewSettlementHandler(
			mockSettlementService,
			mockTradeStore,
			mockLedgerStore,
			mockOrderStore,
		)
	})

	Describe("RunSettlement", func() {
		It("should run settlement successfully", func() {
			router.POST("/settlement/run", settlementHandler.RunSettlement)

			req, _ := http.NewRequest("POST", "/settlement/run", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response).To(HaveKey("settled_count"))
			Expect(response).To(HaveKey("failed_count"))
			Expect(response).To(HaveKey("ledger_entries_written"))
		})

		It("should return settlement statistics", func() {
			mockSettlementService.SetResult(&models.SettlementResult{
				SettledCount:         5,
				FailedCount:          0,
				LedgerEntriesWritten: 20,
				ProcessedAt:          time.Now(),
			})

			router.POST("/settlement/run", settlementHandler.RunSettlement)

			req, _ := http.NewRequest("POST", "/settlement/run", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response["settled_count"]).To(BeNumerically("==", 5))
			Expect(response["ledger_entries_written"]).To(BeNumerically("==", 20))
		})
	})

	Describe("GetSettlementDetails", func() {
		It("should get settlement details successfully", func() {
			tradeID := uuid.New()
			buyOrderID := uuid.New()
			sellOrderID := uuid.New()

			mockTradeStore.SetTrade(tradeID, &models.Trade{
				ID:          tradeID,
				BuyOrderID:  buyOrderID,
				SellOrderID: sellOrderID,
				Symbol:      "BTC-USD",
				Price:       decimal.NewFromFloat(50000),
				Quantity:    decimal.NewFromFloat(1.0),
				Status:      models.TradeStatusSettled,
			})

			mockOrderStore.SetOrder(&models.Order{
				ID:     buyOrderID,
				Side:   models.OrderSideBuy,
				Status: models.OrderStatusFilled,
			})

			mockOrderStore.SetOrder(&models.Order{
				ID:     sellOrderID,
				Side:   models.OrderSideSell,
				Status: models.OrderStatusFilled,
			})

			router.GET("/settlement/:trade_id", settlementHandler.GetSettlementDetails)

			req, _ := http.NewRequest("GET", "/settlement/"+tradeID.String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response).To(HaveKey("trade"))
			Expect(response).To(HaveKey("buy_order"))
			Expect(response).To(HaveKey("sell_order"))
			Expect(response).To(HaveKey("ledger_entries"))
		})

		It("should return 400 for invalid trade ID", func() {
			router.GET("/settlement/:trade_id", settlementHandler.GetSettlementDetails)

			req, _ := http.NewRequest("GET", "/settlement/invalid-uuid", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})

		It("should return 404 for non-existent trade", func() {
			router.GET("/settlement/:trade_id", settlementHandler.GetSettlementDetails)

			req, _ := http.NewRequest("GET", "/settlement/"+uuid.New().String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusNotFound))
		})
	})

	Describe("SettleTradeByID", func() {
		It("should settle specific trade successfully", func() {
			tradeID := uuid.New()
			mockSettlementService.SetTradeSettleable(tradeID, true)

			router.POST("/settlement/trade/:trade_id", settlementHandler.SettleTradeByID)

			req, _ := http.NewRequest("POST", "/settlement/trade/"+tradeID.String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response["status"]).To(Equal("settled"))
		})

		It("should return 400 for invalid trade ID", func() {
			router.POST("/settlement/trade/:trade_id", settlementHandler.SettleTradeByID)

			req, _ := http.NewRequest("POST", "/settlement/trade/invalid-uuid", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Describe("GetSettlementStats", func() {
		It("should get settlement statistics", func() {
			mockTradeStore.SetTradeCount(100)
			mockTradeStore.SetPendingTradeCount(10)

			router.GET("/settlement/stats", settlementHandler.GetSettlementStats)

			req, _ := http.NewRequest("GET", "/settlement/stats", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response).To(HaveKey("total_trades"))
			Expect(response).To(HaveKey("settled_trades"))
			Expect(response).To(HaveKey("pending_trades"))
			Expect(response).To(HaveKey("settlement_rate"))
		})
	})
})

// Mock SettlementService
type MockSettlementService struct {
	result           *models.SettlementResult
	settleableTrades map[uuid.UUID]bool
}

func NewMockSettlementService() *MockSettlementService {
	return &MockSettlementService{
		result: &models.SettlementResult{
			SettledCount:         0,
			FailedCount:          0,
			LedgerEntriesWritten: 0,
			ProcessedAt:          time.Now(),
		},
		settleableTrades: make(map[uuid.UUID]bool),
	}
}

func (m *MockSettlementService) SetResult(result *models.SettlementResult) {
	m.result = result
}

func (m *MockSettlementService) SetTradeSettleable(tradeID uuid.UUID, settleable bool) {
	m.settleableTrades[tradeID] = settleable
}

func (m *MockSettlementService) SettlePendingTrades(ctx context.Context) (*models.SettlementResult, error) {
	return m.result, nil
}

func (m *MockSettlementService) SettleTradeByID(ctx context.Context, tradeID uuid.UUID) error {
	if settleable, exists := m.settleableTrades[tradeID]; exists && settleable {
		return nil
	}
	return models.ErrTradeNotFound
}

// Extended MockTradeStore
func (m *MockTradeStore) SetTrade(tradeID uuid.UUID, trade *models.Trade) {
	if m.tradesMap == nil {
		m.tradesMap = make(map[uuid.UUID]*models.Trade)
	}
	m.tradesMap[tradeID] = trade
}

func (m *MockTradeStore) SetTradeCount(count int64) {
	m.tradeCount = count
}

func (m *MockTradeStore) SetPendingTradeCount(count int64) {
	m.pendingTradeCount = count
}

func (m *MockTradeStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Trade, error) {
	if m.tradesMap == nil {
		return nil, models.ErrTradeNotFound
	}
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

// Add fields to MockTradeStore
type MockTradeStore struct {
	trades            map[uuid.UUID][]models.Trade
	tradesMap         map[uuid.UUID]*models.Trade
	tradeCount        int64
	pendingTradeCount int64
}

func (m *MockTradeStore) ListByTrade(ctx context.Context, tradeID uuid.UUID) ([]models.LedgerEntry, error) {
	return []models.LedgerEntry{}, nil
}

// Made with Bob
