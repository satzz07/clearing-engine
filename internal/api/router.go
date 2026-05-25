package api

import (
	"github.com/gin-gonic/gin"
	"github.com/sathvikallundi/clearing-engine/internal/api/handler"
	"github.com/sathvikallundi/clearing-engine/internal/api/middleware"
	"github.com/sathvikallundi/clearing-engine/internal/engine"
	"github.com/sathvikallundi/clearing-engine/internal/settlement"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

// Router holds all dependencies for API routing
type Router struct {
	accountHandler    *handler.AccountHandler
	orderHandler      *handler.OrderHandler
	tradeHandler      *handler.TradeHandler
	settlementHandler *handler.SettlementHandler
	systemHandler     *handler.SystemHandler
}

// NewRouter creates a new API router with all dependencies
func NewRouter(
	accountStore *store.AccountStore,
	orderStore *store.OrderStore,
	tradeStore *store.TradeStore,
	ledgerStore *store.LedgerStore,
	dbStore *store.Store,
	matchingEngine *engine.MatchingEngine,
	settlementService *settlement.Service,
) *Router {
	return &Router{
		accountHandler:    handler.NewAccountHandler(accountStore, ledgerStore),
		orderHandler:      handler.NewOrderHandler(orderStore, tradeStore, matchingEngine),
		tradeHandler:      handler.NewTradeHandler(tradeStore),
		settlementHandler: handler.NewSettlementHandler(settlementService, tradeStore, ledgerStore, orderStore),
		systemHandler:     handler.NewSystemHandler(dbStore, orderStore, tradeStore, matchingEngine),
	}
}

// SetupRoutes configures all API routes
func (r *Router) SetupRoutes(router *gin.Engine) {
	// Apply global middleware
	router.Use(middleware.Logger())
	router.Use(middleware.CustomRecovery())
	router.Use(middleware.CORS())

	// Health and system endpoints (no /api prefix)
	router.GET("/health", r.systemHandler.Health)
	router.GET("/ping", r.systemHandler.Ping)
	router.GET("/metrics", r.systemHandler.Metrics)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Account endpoints
		accounts := v1.Group("/accounts")
		{
			accounts.POST("", r.accountHandler.CreateAccount)
			accounts.GET("/:id", r.accountHandler.GetAccount)
			accounts.GET("/:id/ledger", r.accountHandler.GetAccountLedger)
			accounts.GET("", r.accountHandler.ListAccountsByOwner) // ?owner=:owner
		}

		// Order endpoints
		orders := v1.Group("/orders")
		{
			orders.POST("", r.orderHandler.CreateOrder)
			orders.GET("/:id", r.orderHandler.GetOrder)
			orders.DELETE("/:id", r.orderHandler.CancelOrder)
			orders.GET("", r.orderHandler.ListOrdersByAccount) // ?account_id=:account_id
		}

		// Order book endpoint
		v1.GET("/orderbook/:symbol", r.orderHandler.GetOrderBook)

		// Trade endpoints
		trades := v1.Group("/trades")
		{
			trades.GET("", r.tradeHandler.ListTrades) // ?symbol=:symbol&status=:status
			trades.GET("/:id", r.tradeHandler.GetTrade)
		}

		// Settlement endpoints
		settlement := v1.Group("/settlement")
		{
			settlement.POST("/run", r.settlementHandler.RunSettlement)
			settlement.GET("/:trade_id", r.settlementHandler.GetSettlementDetails)
			settlement.POST("/trade/:trade_id", r.settlementHandler.SettleTradeByID)
			settlement.GET("/stats", r.settlementHandler.GetSettlementStats)
		}

		// System endpoints
		system := v1.Group("/system")
		{
			system.GET("/db-stats", r.systemHandler.DatabaseStats)
		}
	}
}

// SetupRouter creates and configures a new Gin router
func SetupRouter(
	accountStore *store.AccountStore,
	orderStore *store.OrderStore,
	tradeStore *store.TradeStore,
	ledgerStore *store.LedgerStore,
	dbStore *store.Store,
	matchingEngine *engine.MatchingEngine,
	settlementService *settlement.Service,
) *gin.Engine {
	// Create Gin router
	router := gin.New()

	// Create API router
	apiRouter := NewRouter(
		accountStore,
		orderStore,
		tradeStore,
		ledgerStore,
		dbStore,
		matchingEngine,
		settlementService,
	)

	// Setup routes
	apiRouter.SetupRoutes(router)

	return router
}

// Made with Bob
