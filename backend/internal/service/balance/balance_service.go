package balanceService

import (
	"context"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/repository"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

const defaultWalletID = "00000000-0000-0000-0000-000000000001"

// Service handles balance business logic
type Service struct {
	repo repository.WalletRepository
}

// NewService creates a new balance service
func NewService(repo repository.WalletRepository) *Service {
	return &Service{repo: repo}
}

// BalanceResponse represents a balance response
type BalanceResponse struct {
	Balance int64 `json:"balance"` // Balance in cents
}

// GetBalance retrieves the current wallet balance
func (s *Service) GetBalance(ctx context.Context) (*BalanceResponse, error) {
	wallet, err := s.repo.GetWallet(ctx, defaultWalletID)
	if err != nil {
		return nil, errors.ErrWalletNotFound
	}

	return &BalanceResponse{
		Balance: wallet.Balance,
	}, nil
}
