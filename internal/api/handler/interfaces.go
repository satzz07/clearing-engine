package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/satzz07/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

type DBStore interface {
	Health(ctx context.Context) error
	Stats() *pgxpool.Stat
}

type AccountStore interface {
	Create(ctx context.Context, owner, asset string, balance decimal.Decimal) (*models.Account, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Account, error)
	ListByOwner(ctx context.Context, owner string) ([]models.Account, error)
}

type LedgerStore interface {
	ListByAccount(ctx context.Context, accountID uuid.UUID, page, limit int) (*models.PaginatedLedgerResponse, error)
	ListByTrade(ctx context.Context, tradeID uuid.UUID) ([]models.LedgerEntry, error)
}

type OrderStore interface {
	Create(ctx context.Context, order *models.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error)
	ListByAccount(ctx context.Context, accountID uuid.UUID) ([]models.Order, error)
}

type TradeStore interface {
	ListByOrder(ctx context.Context, orderID uuid.UUID) ([]models.Trade, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Trade, error)
	GetTradeCount(ctx context.Context) (int64, error)
	GetPendingTradeCount(ctx context.Context) (int64, error)
	ListBySymbol(ctx context.Context, symbol string, status *models.TradeStatus) ([]models.Trade, error)
	GetPendingTrades(ctx context.Context) ([]models.Trade, error)
}

type MatchingEngine interface {
	MatchOrder(ctx context.Context, order *models.Order) ([]models.Trade, error)
	CancelOrder(ctx context.Context, orderID uuid.UUID) error
	GetOrderBookDepth(ctx context.Context, symbol string, levels int) (*models.OrderBookDepth, error)
	GetActiveOrderBookCount() int
}

type SettlementService interface {
	SettlePendingTrades(ctx context.Context) (*models.SettlementResult, error)
	SettleTradeByID(ctx context.Context, tradeID uuid.UUID) error
}

// Made with Bob
