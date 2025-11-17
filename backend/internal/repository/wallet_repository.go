package repository

import (
	"context"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/domain"
)

// WalletRepository defines the interface for wallet data operations
type WalletRepository interface {
	// GetWallet retrieves a wallet by ID
	GetWallet(ctx context.Context, walletID string) (*domain.Wallet, error)

	// UpdateBalance updates the wallet balance within a transaction
	UpdateBalance(ctx context.Context, walletID string, newBalance int64) error

	// CreateTransaction creates a new transaction record
	CreateTransaction(ctx context.Context, transaction *domain.Transaction) error

	// GetTransactions retrieves all transactions for a wallet, ordered by created_at DESC
	GetTransactions(ctx context.Context, walletID string, limit, offset int) ([]*domain.Transaction, error)

	// GetTransactionCount returns the total count of transactions for a wallet
	GetTransactionCount(ctx context.Context, walletID string) (int, error)

	// BeginTx starts a new database transaction
	BeginTx(ctx context.Context) (WalletTx, error)
}

// WalletTx represents a database transaction
type WalletTx interface {
	// GetWallet retrieves a wallet by ID within the transaction
	GetWallet(ctx context.Context, walletID string) (*domain.Wallet, error)

	// UpdateBalance updates the wallet balance within the transaction
	UpdateBalance(ctx context.Context, walletID string, newBalance int64) error

	// CreateTransaction creates a new transaction record within the transaction
	CreateTransaction(ctx context.Context, transaction *domain.Transaction) error

	// Commit commits the transaction
	Commit() error

	// Rollback rolls back the transaction
	Rollback() error
}
