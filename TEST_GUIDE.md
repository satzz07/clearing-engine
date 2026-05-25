# Test Guide for Clearing Engine

This document provides comprehensive information about the test suite for the Clearing Engine project.

## Test Framework

The project uses **Ginkgo** (BDD testing framework) and **Gomega** (matcher library) for writing expressive and maintainable tests.

## Test Structure

```
clearing-engine/
├── internal/
│   ├── models/
│   │   ├── models_test.go          # Model behavior tests
│   │   └── types_test.go           # Type validation tests
│   ├── engine/
│   │   ├── orderbook_test.go       # Order book functionality tests
│   │   └── netting_test.go         # Position netting tests
│   └── api/
│       └── handler/
│           ├── account_handler_test.go     # Account API tests
│           ├── order_handler_test.go       # Order API tests
│           ├── settlement_handler_test.go  # Settlement API tests
│           └── system_handler_test.go      # System API tests
```

## Running Tests

### Run All Tests
```bash
make test
```

### Run Unit Tests Only
```bash
make test-unit
```

### Run Integration Tests
```bash
make test-integration
```

### Run Tests with Coverage
```bash
make test-coverage
```

### Watch Mode (Auto-run on file changes)
```bash
make test-watch
```

### Run Specific Test Suite
```bash
# Run model tests
ginkgo -v internal/models

# Run engine tests
ginkgo -v internal/engine

# Run handler tests
ginkgo -v internal/api/handler
```

## Test Coverage

### Models Package
- ✅ Order model methods (RemainingQuantity, IsFilled, IsActive, UpdateFilledQuantity)
- ✅ Trade model methods (TotalValue)
- ✅ CreateOrderRequest validation
- ✅ Type validation (OrderSide, OrderType, OrderStatus, TradeStatus, EntryType)

### Engine Package
- ✅ OrderBook operations (AddOrder, RemoveOrder, GetBestBid, GetBestAsk)
- ✅ Price-time priority sorting
- ✅ Price compatibility checking
- ✅ Position netting calculations
- ✅ Net position validation

### API Handlers
- ✅ Account creation and retrieval
- ✅ Ledger entry pagination
- ✅ Order creation with validation
- ✅ Order cancellation
- ✅ Order book depth retrieval
- ✅ Settlement execution
- ✅ Settlement statistics
- ✅ Health checks
- ✅ System metrics

## Test Patterns

### BDD Style with Ginkgo

```go
var _ = Describe("OrderBook", func() {
    var orderBook *engine.OrderBook

    BeforeEach(func() {
        orderBook = engine.NewOrderBook("BTC-USD", nil)
    })

    Describe("AddOrder", func() {
        Context("when adding buy orders", func() {
            It("should add order to bids", func() {
                orderBook.AddOrder(order)
                Expect(orderBook.GetBestBid()).NotTo(BeNil())
            })
        })
    })
})
```

### Mock Objects

The test suite uses mock implementations for external dependencies:

```go
type MockAccountStore struct {
    accounts map[uuid.UUID]*models.Account
}

func (m *MockAccountStore) Create(ctx context.Context, owner, asset string, balance decimal.Decimal) (*models.Account, error) {
    // Mock implementation
}
```

### HTTP Handler Testing

```go
router := gin.New()
router.POST("/accounts", accountHandler.CreateAccount)

req, _ := http.NewRequest("POST", "/accounts", bytes.NewBuffer(body))
w := httptest.NewRecorder()
router.ServeHTTP(w, req)

Expect(w.Code).To(Equal(http.StatusCreated))
```

## Test Scenarios Covered

### 1. Model Validation
- Valid and invalid order sides
- Valid and invalid order types
- Price and quantity validation
- Balance validation

### 2. Order Matching
- Price-time priority
- Partial fills
- Full fills
- Price compatibility

### 3. API Endpoints
- Success cases (200, 201)
- Client errors (400, 404)
- Server errors (500, 503)
- Input validation
- UUID validation

### 4. Settlement
- Pending trade settlement
- Individual trade settlement
- Settlement statistics
- Ledger entry creation

### 5. System Health
- Database connectivity
- Health check responses
- Metrics collection

## Best Practices

1. **Use Descriptive Test Names**: Tests should clearly describe what they're testing
2. **Arrange-Act-Assert**: Structure tests with clear setup, execution, and verification
3. **Mock External Dependencies**: Use mocks for database, external services
4. **Test Edge Cases**: Include boundary conditions and error scenarios
5. **Keep Tests Independent**: Each test should be able to run in isolation
6. **Use BeforeEach for Setup**: Common setup code in BeforeEach blocks
7. **Clean Test Data**: Ensure tests don't leave side effects

## Adding New Tests

### 1. Create Test File
```go
package mypackage_test

import (
    "testing"
    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

func TestMyPackage(t *testing.T) {
    RegisterFailHandler(Fail)
    RunSpecs(t, "MyPackage Suite")
}
```

### 2. Write Test Specs
```go
var _ = Describe("MyFeature", func() {
    It("should do something", func() {
        // Test implementation
    })
})
```

### 3. Run Tests
```bash
ginkgo -v path/to/package
```

## Continuous Integration

Tests are designed to run in CI/CD pipelines:

```yaml
# Example GitHub Actions
- name: Run Tests
  run: make test

- name: Upload Coverage
  run: make test-coverage
```

## Troubleshooting

### Tests Failing Locally
1. Ensure all dependencies are installed: `go mod download`
2. Check Go version: `go version` (requires 1.22+)
3. Install Ginkgo: `go install github.com/onsi/ginkgo/v2/ginkgo@latest`

### Mock Issues
- Ensure mock implementations match interface signatures
- Verify mock setup in BeforeEach blocks

### Race Conditions
- Run with race detector: `ginkgo -race`
- Check for shared state between tests

## Coverage Goals

- **Unit Tests**: > 80% coverage
- **Integration Tests**: > 70% coverage
- **Critical Paths**: 100% coverage (matching, settlement)

## Future Enhancements

- [ ] Add benchmark tests for performance-critical code
- [ ] Add property-based testing for complex algorithms
- [ ] Add end-to-end tests with real database
- [ ] Add load testing scenarios
- [ ] Add mutation testing

## Resources

- [Ginkgo Documentation](https://onsi.github.io/ginkgo/)
- [Gomega Matchers](https://onsi.github.io/gomega/)
- [Go Testing Best Practices](https://golang.org/doc/tutorial/add-a-test)
