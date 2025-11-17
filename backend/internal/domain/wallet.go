package domain

import (
	"errors"
	"time"
)

// Wallet represents a wallet domain entity
type Wallet struct {
	ID        string
	Balance   int64 // Balance in cents
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeDeposit TransactionType = "deposit"
	TransactionTypePayment TransactionType = "payment"
)

// Transaction represents a transaction domain entity
type Transaction struct {
	ID        string
	WalletID  string
	Type      TransactionType
	Amount    int64 // Amount in cents
	CreatedAt time.Time
}

// ValidateAmount validates that an amount is positive
func ValidateAmount(amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	return nil
}

// ValidatePayment validates that a payment can be made (amount is valid and balance is sufficient)
func (w *Wallet) ValidatePayment(amount int64) error {
	if err := ValidateAmount(amount); err != nil {
		return err
	}
	if w.Balance < amount {
		return errors.New("insufficient balance")
	}
	return nil
}

// Deposit adds funds to the wallet
func (w *Wallet) Deposit(amount int64) error {
	if err := ValidateAmount(amount); err != nil {
		return err
	}
	w.Balance += amount
	w.UpdatedAt = time.Now()
	return nil
}

// Payment deducts funds from the wallet
func (w *Wallet) Payment(amount int64) error {
	if err := w.ValidatePayment(amount); err != nil {
		return err
	}
	w.Balance -= amount
	w.UpdatedAt = time.Now()
	return nil
}

// IsDeposit checks if the transaction is a deposit
func (t *Transaction) IsDeposit() bool {
	return t.Type == TransactionTypeDeposit
}

// IsPayment checks if the transaction is a payment
func (t *Transaction) IsPayment() bool {
	return t.Type == TransactionTypePayment
}

// NewTransaction creates a new transaction
func NewTransaction(walletID string, transactionType TransactionType, amount int64) *Transaction {
	return &Transaction{
		WalletID:  walletID,
		Type:      transactionType,
		Amount:    amount,
		CreatedAt: time.Now(),
	}
}
