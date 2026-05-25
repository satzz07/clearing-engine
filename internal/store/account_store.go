package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/satzz07/clearing-engine/internal/models"
	"github.com/shopspring/decimal"
)

// AccountStore handles account-related database operations
type AccountStore struct {
	store *Store
}

// NewAccountStore creates a new account store
func NewAccountStore(store *Store) *AccountStore {
	return &AccountStore{store: store}
}

// Create creates a new account
func (as *AccountStore) Create(ctx context.Context, owner, asset string, balance decimal.Decimal) (*models.Account, error) {
	if balance.LessThan(decimal.Zero) {
		return nil, models.ErrInvalidBalance
	}

	query := `
		INSERT INTO accounts (owner, asset, balance)
		VALUES ($1, $2, $3)
		RETURNING id, owner, asset, balance, created_at
	`

	var account models.Account
	err := as.store.pool.QueryRow(ctx, query, owner, asset, balance).Scan(
		&account.ID,
		&account.Owner,
		&account.Asset,
		&account.Balance,
		&account.CreatedAt,
	)

	if err != nil {
		if err.Error() == "ERROR: duplicate key value violates unique constraint \"accounts_owner_asset_key\" (SQLSTATE 23505)" {
			return nil, models.ErrAccountAlreadyExists
		}
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	return &account, nil
}

// GetByID retrieves an account by ID
func (as *AccountStore) GetByID(ctx context.Context, id uuid.UUID) (*models.Account, error) {
	query := `
		SELECT id, owner, asset, balance, created_at
		FROM accounts
		WHERE id = $1
	`

	var account models.Account
	err := as.store.pool.QueryRow(ctx, query, id).Scan(
		&account.ID,
		&account.Owner,
		&account.Asset,
		&account.Balance,
		&account.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	return &account, nil
}

// GetByOwnerAndAsset retrieves an account by owner and asset
func (as *AccountStore) GetByOwnerAndAsset(ctx context.Context, owner, asset string) (*models.Account, error) {
	query := `
		SELECT id, owner, asset, balance, created_at
		FROM accounts
		WHERE owner = $1 AND asset = $2
	`

	var account models.Account
	err := as.store.pool.QueryRow(ctx, query, owner, asset).Scan(
		&account.ID,
		&account.Owner,
		&account.Asset,
		&account.Balance,
		&account.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	return &account, nil
}

// UpdateBalance updates an account's balance
func (as *AccountStore) UpdateBalance(ctx context.Context, tx pgx.Tx, accountID uuid.UUID, newBalance decimal.Decimal) error {
	if newBalance.LessThan(decimal.Zero) {
		return models.ErrInvalidBalance
	}

	query := `
		UPDATE accounts
		SET balance = $1
		WHERE id = $2
	`

	var result pgconn.CommandTag
	var err error

	if tx != nil {
		result, err = tx.Exec(ctx, query, newBalance, accountID)
	} else {
		result, err = as.store.pool.Exec(ctx, query, newBalance, accountID)
	}

	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	if result.RowsAffected() == 0 {
		return models.ErrAccountNotFound
	}

	return nil
}

// GetBalanceForUpdate retrieves an account's balance with row lock for update
func (as *AccountStore) GetBalanceForUpdate(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) (decimal.Decimal, error) {
	query := `
		SELECT balance
		FROM accounts
		WHERE id = $1
		FOR UPDATE
	`

	var balance decimal.Decimal
	err := tx.QueryRow(ctx, query, accountID).Scan(&balance)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return decimal.Zero, models.ErrAccountNotFound
		}
		return decimal.Zero, fmt.Errorf("failed to get balance for update: %w", err)
	}

	return balance, nil
}

// ListByOwner retrieves all accounts for a specific owner
func (as *AccountStore) ListByOwner(ctx context.Context, owner string) ([]models.Account, error) {
	query := `
		SELECT id, owner, asset, balance, created_at
		FROM accounts
		WHERE owner = $1
		ORDER BY created_at DESC
	`

	rows, err := as.store.pool.Query(ctx, query, owner)
	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var account models.Account
		err := rows.Scan(
			&account.ID,
			&account.Owner,
			&account.Asset,
			&account.Balance,
			&account.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating accounts: %w", err)
	}

	return accounts, nil
}

// Made with Bob
