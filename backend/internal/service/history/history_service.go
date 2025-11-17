package historyService

import (
	"context"
	"fmt"

	"github.com/buddi/workshop/highlevel/backend/backend/internal/domain"
	"github.com/buddi/workshop/highlevel/backend/backend/internal/repository"
	"github.com/buddi/workshop/highlevel/backend/backend/pkg/errors"
)

const (
	defaultWalletID = "00000000-0000-0000-0000-000000000001"
	defaultLimit    = 50
)

// Service handles transaction history business logic
type Service struct {
	repo repository.WalletRepository
}

// NewService creates a new history service
func NewService(repo repository.WalletRepository) *Service {
	return &Service{repo: repo}
}

// HistoryResponse represents a history response
type HistoryResponse struct {
	Transactions []*domain.Transaction `json:"transactions"`
	Total        int                   `json:"total"`
}

// GetHistory retrieves transaction history
func (s *Service) GetHistory(ctx context.Context, limit, offset int) (*HistoryResponse, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if offset < 0 {
		offset = 0
	}

	// Verify wallet exists
	_, err := s.repo.GetWallet(ctx, defaultWalletID)
	if err != nil {
		return nil, errors.ErrWalletNotFound
	}

	transactions, err := s.repo.GetTransactions(ctx, defaultWalletID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions: %w", err)
	}

	total, err := s.repo.GetTransactionCount(ctx, defaultWalletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction count: %w", err)
	}

	return &HistoryResponse{
		Transactions: transactions,
		Total:        total,
	}, nil
}
