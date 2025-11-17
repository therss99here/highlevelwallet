import React, { useState } from 'react';
import { walletAPI } from '../services/api';
import { dollarsToCents, formatCurrency } from '../types/wallet';

interface PaymentFormProps {
  onSuccess: (newBalance: number) => void;
  currentBalance: number;
}

export const PaymentForm: React.FC<PaymentFormProps> = ({
  onSuccess,
  currentBalance,
}) => {
  const [amount, setAmount] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const validateAmount = (value: string): string | null => {
    const numValue = parseFloat(value);
    if (isNaN(numValue) || numValue <= 0) {
      return 'Amount must be a positive number';
    }
    const amountInCents = dollarsToCents(numValue);
    if (amountInCents > currentBalance) {
      return `Insufficient balance. Available: ${formatCurrency(currentBalance)}`;
    }
    return null;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    const validationError = validateAmount(amount);
    if (validationError) {
      setError(validationError);
      return;
    }

    setIsLoading(true);
    try {
      const amountInCents = dollarsToCents(parseFloat(amount));
      const response = await walletAPI.payment({ amount: amountInCents });
      onSuccess(response.new_balance);
      setAmount('');
    } catch (err: any) {
      const errorMessage =
        err.response?.data?.message || 'Failed to process payment. Please try again.';
      setError(errorMessage);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="payment-form">
      <h3>Make Payment</h3>
      <form onSubmit={handleSubmit}>
        <div>
          <label htmlFor="payment-amount">Amount ($)</label>
          <input
            id="payment-amount"
            type="number"
            step="0.01"
            min="0.01"
            value={amount}
            onChange={(e) => {
              setAmount(e.target.value);
              setError('');
            }}
            placeholder="0.00"
            required
            disabled={isLoading}
          />
        </div>
        {error && <div className="error">{error}</div>}
        <button type="submit" disabled={isLoading}>
          {isLoading ? 'Processing...' : 'Pay'}
        </button>
      </form>
    </div>
  );
};