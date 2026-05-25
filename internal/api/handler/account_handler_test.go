package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/satzz07/clearing-engine/internal/api/handler"
	"github.com/satzz07/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

func TestHandlers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Handlers Suite")
}

var _ = Describe("AccountHandler", func() {
	var (
		router           *gin.Engine
		mockAccountStore *MockAccountStore
		mockLedgerStore  *MockLedgerStore
		accountHandler   *handler.AccountHandler
	)

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)
		router = gin.New()

		mockAccountStore = NewMockAccountStore()
		mockLedgerStore = NewMockLedgerStore()
		accountHandler = handler.NewAccountHandler(mockAccountStore, mockLedgerStore)
	})

	Describe("CreateAccount", func() {
		It("should create account successfully", func() {
			router.POST("/accounts", accountHandler.CreateAccount)

			reqBody := models.CreateAccountRequest{
				Owner:   "Alice",
				Asset:   "BTC",
				Balance: decimal.NewFromFloat(10.0),
			}
			body, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusCreated))

			var response models.Account
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response.Owner).To(Equal("Alice"))
			Expect(response.Asset).To(Equal("BTC"))
		})

		It("should return 400 for invalid request", func() {
			router.POST("/accounts", accountHandler.CreateAccount)

			req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer([]byte("{invalid json}")))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})

		It("should return 400 for negative balance", func() {
			router.POST("/accounts", accountHandler.CreateAccount)

			reqBody := models.CreateAccountRequest{
				Owner:   "Alice",
				Asset:   "BTC",
				Balance: decimal.NewFromFloat(-10.0),
			}
			body, _ := json.Marshal(reqBody)

			req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Describe("GetAccount", func() {
		It("should get account successfully", func() {
			accountID := uuid.New()
			mockAccountStore.SetAccount(&models.Account{
				ID:      accountID,
				Owner:   "Alice",
				Asset:   "BTC",
				Balance: decimal.NewFromFloat(10.0),
			})

			router.GET("/accounts/:id", accountHandler.GetAccount)

			req, _ := http.NewRequest("GET", "/accounts/"+accountID.String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response models.Account
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response.ID).To(Equal(accountID))
		})

		It("should return 400 for invalid UUID", func() {
			router.GET("/accounts/:id", accountHandler.GetAccount)

			req, _ := http.NewRequest("GET", "/accounts/invalid-uuid", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusBadRequest))
		})

		It("should return 404 for non-existent account", func() {
			router.GET("/accounts/:id", accountHandler.GetAccount)

			req, _ := http.NewRequest("GET", "/accounts/"+uuid.New().String(), nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusNotFound))
		})
	})

	Describe("GetAccountLedger", func() {
		It("should get ledger entries with pagination", func() {
			accountID := uuid.New()
			mockLedgerStore.SetLedgerEntries(accountID, []models.LedgerEntry{
				{
					ID:        uuid.New(),
					AccountID: accountID,
					Asset:     "BTC",
					Amount:    decimal.NewFromFloat(1.0),
				},
			})

			router.GET("/accounts/:id/ledger", accountHandler.GetAccountLedger)

			req, _ := http.NewRequest("GET", "/accounts/"+accountID.String()+"/ledger?page=1&limit=10", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))

			var response models.PaginatedLedgerResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response.Page).To(Equal(1))
			Expect(response.Limit).To(Equal(10))
		})

		It("should use default pagination values", func() {
			accountID := uuid.New()
			router.GET("/accounts/:id/ledger", accountHandler.GetAccountLedger)

			req, _ := http.NewRequest("GET", "/accounts/"+accountID.String()+"/ledger", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusOK))
		})
	})
})

// Mock implementations
type MockAccountStore struct {
	accounts map[uuid.UUID]*models.Account
}

func NewMockAccountStore() *MockAccountStore {
	return &MockAccountStore{
		accounts: make(map[uuid.UUID]*models.Account),
	}
}

func (m *MockAccountStore) SetAccount(account *models.Account) {
	m.accounts[account.ID] = account
}

func (m *MockAccountStore) Create(ctx context.Context, owner, asset string, balance decimal.Decimal) (*models.Account, error) {
	if balance.IsNegative() {
		return nil, models.ErrInvalidBalance
	}

	account := &models.Account{
		ID:      uuid.New(),
		Owner:   owner,
		Asset:   asset,
		Balance: balance,
	}
	m.accounts[account.ID] = account
	return account, nil
}

func (m *MockAccountStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Account, error) {
	account, exists := m.accounts[id]
	if !exists {
		return nil, models.ErrAccountNotFound
	}
	return account, nil
}

func (m *MockAccountStore) ListByOwner(ctx context.Context, owner string) ([]models.Account, error) {
	accounts := make([]models.Account, 0)
	for _, account := range m.accounts {
		if account.Owner == owner {
			accounts = append(accounts, *account)
		}
	}
	return accounts, nil
}

type MockLedgerStore struct {
	entries map[uuid.UUID][]models.LedgerEntry
}

func NewMockLedgerStore() *MockLedgerStore {
	return &MockLedgerStore{
		entries: make(map[uuid.UUID][]models.LedgerEntry),
	}
}

func (m *MockLedgerStore) SetLedgerEntries(accountID uuid.UUID, entries []models.LedgerEntry) {
	m.entries[accountID] = entries
}

func (m *MockLedgerStore) ListByAccount(ctx context.Context, accountID uuid.UUID, page, limit int) (*models.PaginatedLedgerResponse, error) {
	entries, exists := m.entries[accountID]
	if !exists {
		entries = []models.LedgerEntry{}
	}

	return &models.PaginatedLedgerResponse{
		Entries: entries,
		Total:   int64(len(entries)),
		Page:    page,
		Limit:   limit,
	}, nil
}

func (m *MockLedgerStore) ListByTrade(ctx context.Context, tradeID uuid.UUID) ([]models.LedgerEntry, error) {
	return []models.LedgerEntry{}, nil
}

// Made with Bob
