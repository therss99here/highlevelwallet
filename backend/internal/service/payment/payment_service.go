package paymentService

import (
	"context"
	"fmt"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/domain"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/repository"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

const defaultWalletID = "00000000-0000-0000-0000-000000000001"

// Service handles payment business logic
type Service struct {
	repo repository.WalletRepository
}

// NewService creates a new payment service
func NewService(repo repository.WalletRepository) *Service {
	return &Service{repo: repo}
}

// PaymentRequest represents a payment request
type PaymentRequest struct {
	Amount int64 `json:"amount"` // Amount in cents
}

// PaymentResponse represents a payment response
type PaymentResponse struct {
	TransactionID string `json:"transaction_id"`
	NewBalance    int64  `json:"new_balance"` // Balance in cents
}

// Payment processes a payment transaction
func (s *Service) Payment(ctx context.Context, req *PaymentRequest) (*PaymentResponse, error) {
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

	// Validate payment (check balance sufficiency)
	if err := wallet.ValidatePayment(req.Amount); err != nil {
		return nil, errors.ErrInsufficientBalance
	}

	// Process payment
	if err := wallet.Payment(req.Amount); err != nil {
		return nil, err
	}

	// Update balance in database
	if err := tx.UpdateBalance(ctx, wallet.ID, wallet.Balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	// Create transaction record
	transaction := domain.NewTransaction(wallet.ID, domain.TransactionTypePayment, req.Amount)
	if err := tx.CreateTransaction(ctx, transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &PaymentResponse{
		TransactionID: transaction.ID,
		NewBalance:    wallet.Balance,
	}, nil
}
