package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/domain"
	"github.com/google/uuid"
)

const (
	defaultWalletID = "00000000-0000-0000-0000-000000000001"
)

// walletRepositoryImpl implements WalletRepository
type walletRepositoryImpl struct {
	db *sql.DB
}

// NewWalletRepository creates a new wallet repository
func NewWalletRepository(db *sql.DB) WalletRepository {
	return &walletRepositoryImpl{db: db}
}

// walletTxImpl implements WalletTx
type walletTxImpl struct {
	tx *sql.Tx
}

// BeginTx starts a new database transaction
func (r *walletRepositoryImpl) BeginTx(ctx context.Context) (WalletTx, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	return &walletTxImpl{tx: tx}, nil
}

// GetWallet retrieves a wallet by ID
func (r *walletRepositoryImpl) GetWallet(ctx context.Context, walletID string) (*domain.Wallet, error) {
	query := `SELECT id, balance, created_at, updated_at FROM wallets WHERE id = $1`

	var wallet domain.Wallet
	err := r.db.QueryRowContext(ctx, query, walletID).Scan(
		&wallet.ID,
		&wallet.Balance,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("wallet not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return &wallet, nil
}

// UpdateBalance updates the wallet balance
func (r *walletRepositoryImpl) UpdateBalance(ctx context.Context, walletID string, newBalance int64) error {
	query := `UPDATE wallets SET balance = $1, updated_at = $2 WHERE id = $3`

	_, err := r.db.ExecContext(ctx, query, newBalance, time.Now(), walletID)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	return nil
}

// CreateTransaction creates a new transaction record
func (r *walletRepositoryImpl) CreateTransaction(ctx context.Context, transaction *domain.Transaction) error {
	if transaction.ID == "" {
		transaction.ID = uuid.New().String()
	}

	query := `INSERT INTO transactions (id, wallet_id, type, amount, created_at) 
	          VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(ctx, query,
		transaction.ID,
		transaction.WalletID,
		string(transaction.Type),
		transaction.Amount,
		transaction.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// GetTransactions retrieves all transactions for a wallet
func (r *walletRepositoryImpl) GetTransactions(ctx context.Context, walletID string, limit, offset int) ([]*domain.Transaction, error) {
	query := `SELECT id, wallet_id, type, amount, created_at 
	          FROM transactions 
	          WHERE wallet_id = $1 
	          ORDER BY created_at DESC 
	          LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, walletID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		var transactionType string
		err := rows.Scan(
			&t.ID,
			&t.WalletID,
			&transactionType,
			&t.Amount,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		t.Type = domain.TransactionType(transactionType)
		transactions = append(transactions, &t)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}

	return transactions, nil
}

// GetTransactionCount returns the total count of transactions for a wallet
func (r *walletRepositoryImpl) GetTransactionCount(ctx context.Context, walletID string) (int, error) {
	query := `SELECT COUNT(*) FROM transactions WHERE wallet_id = $1`

	var count int
	err := r.db.QueryRowContext(ctx, query, walletID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction count: %w", err)
	}

	return count, nil
}

// Transaction methods

// GetWallet retrieves a wallet by ID within the transaction
func (tx *walletTxImpl) GetWallet(ctx context.Context, walletID string) (*domain.Wallet, error) {
	query := `SELECT id, balance, created_at, updated_at FROM wallets WHERE id = $1 FOR UPDATE`

	var wallet domain.Wallet
	err := tx.tx.QueryRowContext(ctx, query, walletID).Scan(
		&wallet.ID,
		&wallet.Balance,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("wallet not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return &wallet, nil
}

// UpdateBalance updates the wallet balance within the transaction
func (tx *walletTxImpl) UpdateBalance(ctx context.Context, walletID string, newBalance int64) error {
	query := `UPDATE wallets SET balance = $1, updated_at = $2 WHERE id = $3`

	_, err := tx.tx.ExecContext(ctx, query, newBalance, time.Now(), walletID)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	return nil
}

// CreateTransaction creates a new transaction record within the transaction
func (tx *walletTxImpl) CreateTransaction(ctx context.Context, transaction *domain.Transaction) error {
	if transaction.ID == "" {
		transaction.ID = uuid.New().String()
	}

	query := `INSERT INTO transactions (id, wallet_id, type, amount, created_at) 
	          VALUES ($1, $2, $3, $4, $5)`

	_, err := tx.tx.ExecContext(ctx, query,
		transaction.ID,
		transaction.WalletID,
		string(transaction.Type),
		transaction.Amount,
		transaction.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// Commit commits the transaction
func (tx *walletTxImpl) Commit() error {
	return tx.tx.Commit()
}

// Rollback rolls back the transaction
func (tx *walletTxImpl) Rollback() error {
	return tx.tx.Rollback()
}
