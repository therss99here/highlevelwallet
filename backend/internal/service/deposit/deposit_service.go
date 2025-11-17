package depositService

import (
	"context"
	"fmt"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/domain"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/repository"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

const defaultWalletID = "00000000-0000-0000-0000-000000000001"

// Service handles deposit business logic
type Service struct {
	repo repository.WalletRepository
}

// NewService creates a new deposit service
func NewService(repo repository.WalletRepository) *Service {
	return &Service{repo: repo}
}

// DepositRequest represents a deposit request
type DepositRequest struct {
	Amount int64 `json:"amount"` // Amount in cents
}

// DepositResponse represents a deposit response
type DepositResponse struct {
	TransactionID string `json:"transaction_id"`
	NewBalance    int64  `json:"new_balance"` // Balance in cents
}

// Deposit processes a deposit transaction
func (s *Service) Deposit(ctx context.Context, req *DepositRequest) (*DepositResponse, error) {
	// Validate amount
	if err := domain.ValidateAmount(req.Amount); err != nil {
		return nil, errors.ErrInvalidAmount
	}

	// Start transaction
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get wallet with lock
	wallet, err := tx.GetWallet(ctx, defaultWalletID)
	if err != nil {
		return nil, errors.ErrWalletNotFound
	}

	// Process deposit
	if err := wallet.Deposit(req.Amount); err != nil {
		return nil, err
	}

	// Update balance in database
	if err := tx.UpdateBalance(ctx, wallet.ID, wallet.Balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	// Create transaction record
	transaction := domain.NewTransaction(wallet.ID, domain.TransactionTypeDeposit, req.Amount)
	if err := tx.CreateTransaction(ctx, transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &DepositResponse{
		TransactionID: transaction.ID,
		NewBalance:    wallet.Balance,
	}, nil
}
