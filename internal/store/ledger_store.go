package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sathvikallundi/clearing-engine/internal/models"
)

// LedgerStore handles ledger entry-related database operations
type LedgerStore struct {
	store *Store
}

// NewLedgerStore creates a new ledger store
func NewLedgerStore(store *Store) *LedgerStore {
	return &LedgerStore{store: store}
}

// Create creates a new ledger entry
func (ls *LedgerStore) Create(ctx context.Context, tx pgx.Tx, entry *models.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (trade_id, account_id, entry_type, asset, amount, balance_before, balance_after)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	err := tx.QueryRow(
		ctx, query,
		entry.TradeID,
		entry.AccountID,
		entry.EntryType,
		entry.Asset,
		entry.Amount,
		entry.BalanceBefore,
		entry.BalanceAfter,
	).Scan(&entry.ID, &entry.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create ledger entry: %w", err)
	}

	return nil
}

// GetByID retrieves a ledger entry by ID
func (ls *LedgerStore) GetByID(ctx context.Context, id uuid.UUID) (*models.LedgerEntry, error) {
	query := `
		SELECT id, trade_id, account_id, entry_type, asset, amount, balance_before, balance_after, created_at
		FROM ledger_entries
		WHERE id = $1
	`

	var entry models.LedgerEntry
	err := ls.store.pool.QueryRow(ctx, query, id).Scan(
		&entry.ID,
		&entry.TradeID,
		&entry.AccountID,
		&entry.EntryType,
		&entry.Asset,
		&entry.Amount,
		&entry.BalanceBefore,
		&entry.BalanceAfter,
		&entry.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrLedgerEntryNotFound
		}
		return nil, fmt.Errorf("failed to get ledger entry: %w", err)
	}

	return &entry, nil
}

// ListByAccount retrieves ledger entries for a specific account with pagination
func (ls *LedgerStore) ListByAccount(ctx context.Context, accountID uuid.UUID, page, limit int) (*models.PaginatedLedgerResponse, error) {
	offset := (page - 1) * limit

	// Get total count
	countQuery := `SELECT COUNT(*) FROM ledger_entries WHERE account_id = $1`
	var total int64
	err := ls.store.pool.QueryRow(ctx, countQuery, accountID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entry count: %w", err)
	}

	// Get paginated entries
	query := `
		SELECT id, trade_id, account_id, entry_type, asset, amount, balance_before, balance_after, created_at
		FROM ledger_entries
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := ls.store.pool.Query(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list ledger entries: %w", err)
	}
	defer rows.Close()

	var entries []models.LedgerEntry
	for rows.Next() {
		var entry models.LedgerEntry
		err := rows.Scan(
			&entry.ID,
			&entry.TradeID,
			&entry.AccountID,
			&entry.EntryType,
			&entry.Asset,
			&entry.Amount,
			&entry.BalanceBefore,
			&entry.BalanceAfter,
			&entry.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ledger entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ledger entries: %w", err)
	}

	return &models.PaginatedLedgerResponse{
		Entries: entries,
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}

// ListByTrade retrieves all ledger entries for a specific trade
func (ls *LedgerStore) ListByTrade(ctx context.Context, tradeID uuid.UUID) ([]models.LedgerEntry, error) {
	query := `
		SELECT id, trade_id, account_id, entry_type, asset, amount, balance_before, balance_after, created_at
		FROM ledger_entries
		WHERE trade_id = $1
		ORDER BY created_at ASC
	`

	rows, err := ls.store.pool.Query(ctx, query, tradeID)
	if err != nil {
		return nil, fmt.Errorf("failed to list ledger entries by trade: %w", err)
	}
	defer rows.Close()

	var entries []models.LedgerEntry
	for rows.Next() {
		var entry models.LedgerEntry
		err := rows.Scan(
			&entry.ID,
			&entry.TradeID,
			&entry.AccountID,
			&entry.EntryType,
			&entry.Asset,
			&entry.Amount,
			&entry.BalanceBefore,
			&entry.BalanceAfter,
			&entry.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ledger entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ledger entries: %w", err)
	}

	return entries, nil
}

// VerifyDoubleEntryInvariant verifies that debits equal credits for a trade
func (ls *LedgerStore) VerifyDoubleEntryInvariant(ctx context.Context, tradeID uuid.UUID) error {
	query := `
		SELECT
			SUM(CASE WHEN entry_type = 'DEBIT' THEN amount ELSE 0 END) as total_debits,
			SUM(CASE WHEN entry_type = 'CREDIT' THEN amount ELSE 0 END) as total_credits
		FROM ledger_entries
		WHERE trade_id = $1
	`

	var totalDebits, totalCredits float64
	err := ls.store.pool.QueryRow(ctx, query, tradeID).Scan(&totalDebits, &totalCredits)
	if err != nil {
		return fmt.Errorf("failed to verify double-entry invariant: %w", err)
	}

	// Check if debits equal credits (with small tolerance for floating point)
	if totalDebits != totalCredits {
		return models.ErrLedgerInvariantViolation
	}

	return nil
}

// GetAccountBalance retrieves the current balance from the latest ledger entry
func (ls *LedgerStore) GetAccountBalance(ctx context.Context, accountID uuid.UUID, asset string) (*models.LedgerEntry, error) {
	query := `
		SELECT id, trade_id, account_id, entry_type, asset, amount, balance_before, balance_after, created_at
		FROM ledger_entries
		WHERE account_id = $1 AND asset = $2
		ORDER BY created_at DESC
		LIMIT 1
	`

	var entry models.LedgerEntry
	err := ls.store.pool.QueryRow(ctx, query, accountID, asset).Scan(
		&entry.ID,
		&entry.TradeID,
		&entry.AccountID,
		&entry.EntryType,
		&entry.Asset,
		&entry.Amount,
		&entry.BalanceBefore,
		&entry.BalanceAfter,
		&entry.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrLedgerEntryNotFound
		}
		return nil, fmt.Errorf("failed to get account balance: %w", err)
	}

	return &entry, nil
}

// Made with Bob
