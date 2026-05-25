package models

import "errors"

// Domain errors
var (
	// Account errors
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists for this owner and asset")
	ErrInsufficientBalance  = errors.New("insufficient balance")
	ErrInvalidBalance       = errors.New("invalid balance: must be non-negative")

	// Order errors
	ErrOrderNotFound       = errors.New("order not found")
	ErrInvalidOrderSide    = errors.New("invalid order side: must be 'buy' or 'sell'")
	ErrInvalidOrderType    = errors.New("invalid order type: must be 'limit' or 'market'")
	ErrInvalidOrderStatus  = errors.New("invalid order status")
	ErrInvalidPrice        = errors.New("invalid price: must be greater than zero")
	ErrInvalidQuantity     = errors.New("invalid quantity: must be greater than zero")
	ErrOrderNotCancellable = errors.New("order cannot be cancelled: already filled or cancelled")
	ErrOrderNotActive      = errors.New("order is not active")

	// Trade errors
	ErrTradeNotFound         = errors.New("trade not found")
	ErrInvalidTradeStatus    = errors.New("invalid trade status")
	ErrTradeAlreadySettled   = errors.New("trade already settled")
	ErrTradeSettlementFailed = errors.New("trade settlement failed")

	// Ledger errors
	ErrLedgerEntryNotFound      = errors.New("ledger entry not found")
	ErrInvalidEntryType         = errors.New("invalid entry type: must be 'DEBIT' or 'CREDIT'")
	ErrInvalidAmount            = errors.New("invalid amount: must be greater than zero")
	ErrLedgerInvariantViolation = errors.New("ledger invariant violation: debits must equal credits")

	// Matching errors
	ErrNoMatchingOrders   = errors.New("no matching orders available")
	ErrPriceNotCompatible = errors.New("price not compatible for matching")

	// Settlement errors
	ErrSettlementFailed = errors.New("settlement failed")
	ErrNoPendingTrades  = errors.New("no pending trades to settle")

	// Validation errors
	ErrInvalidInput     = errors.New("invalid input")
	ErrMissingParameter = errors.New("missing required parameter")
	ErrInvalidUUID      = errors.New("invalid UUID format")

	// Database errors
	ErrDatabaseConnection = errors.New("database connection error")
	ErrTransactionFailed  = errors.New("transaction failed")
	ErrQueryFailed        = errors.New("query execution failed")
)

// Made with Bob
