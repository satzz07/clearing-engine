package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/satzz07/clearing-engine/internal/api/handler"
	"github.com/satzz07/clearing-engine/internal/models"
)

var _ = Describe("SystemHandler", func() {
	var (
		router             *gin.Engine
		mockDBStore        *MockDBStore
		mockOrderStore     *MockOrderStore
		mockTradeStore     *MockTradeStore
		mockMatchingEngine *MockMatchingEngine
		systemHandler      *handler.SystemHandler
	)

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)
		router = gin.New()

		mockDBStore = NewMockDBStore()
		mockOrderStore = NewMockOrderStore()
		mockTradeStore = NewMockTradeStore()
		mockMatchingEngine = NewMockMatchingEngine()
		systemHandler = handler.NewSystemHandler(
			mockDBStore,
			mockOrderStore,
			mockTradeStore,
			mockMatchingEngine,
		)
	})

	Describe("Health", func() {
		It("should return healthy status", func() {
			mockDBStore.SetHealthy(true)
			router.GET("/health", systemHandler.Health)

			req, _ := http.NewRequest("GET", "/health", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response models.HealthStatus
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response.Status).To(Equal("ok"))
			Expect(response.Database).To(Equal("ok"))
		})

		It("should return unhealthy status when database is down", func() {
			mockDBStore.SetHealthy(false)
			router.GET("/health", systemHandler.Health)

			req, _ := http.NewRequest("GET", "/health", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusServiceUnavailable))
		})
	})

	Describe("Metrics", func() {
		It("should return system metrics", func() {
			mockTradeStore.SetTradeCount(100)
			mockTradeStore.SetPendingTradeCount(10)

			router.GET("/metrics", systemHandler.Metrics)

			req, _ := http.NewRequest("GET", "/metrics", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response models.MetricsResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response.TradesTotal).To(Equal(int64(100)))
			Expect(response.PendingTrades).To(Equal(int64(10)))
		})
	})

	Describe("Ping", func() {
		It("should return pong", func() {
			router.GET("/ping", systemHandler.Ping)

			req, _ := http.NewRequest("GET", "/ping", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response["message"]).To(Equal("pong"))
		})
	})
})

// Mock DBStore
type MockDBStore struct {
	healthy bool
}

func NewMockDBStore() *MockDBStore {
	return &MockDBStore{healthy: true}
}

func (m *MockDBStore) SetHealthy(healthy bool) {
	m.healthy = healthy
}

func (m *MockDBStore) Health(ctx context.Context) error {
	if !m.healthy {
		return models.ErrDatabaseConnection
	}
	return nil
}

func (m *MockDBStore) Stats() *pgxpool.Stat {
	return &pgxpool.Stat{}
}

// Made with Bob
