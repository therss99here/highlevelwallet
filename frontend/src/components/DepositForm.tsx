import React, { useState } from 'react';
import { walletAPI } from '../services/api';
import { dollarsToCents } from '../types/wallet';

interface DepositFormProps {
  onSuccess: (newBalance: number) => void;
  currentBalance: number; // Keep in interface but remove from destructuring if not used
}

export const DepositForm: React.FC<DepositFormProps> = ({
  onSuccess,
  // Remove currentBalance from destructuring since it's not used
}) => {
  const [amount, setAmount] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const validateAmount = (value: string): string | null => {
    const numValue = parseFloat(value);
    if (isNaN(numValue) || numValue <= 0) {
      return 'Amount must be a positive number';
    }
    if (numValue > 1000000) {
      return 'Amount cannot exceed $1,000,000';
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
      const response = await walletAPI.deposit({ amount: amountInCents });
      onSuccess(response.new_balance);
      setAmount('');
    } catch (err: any) {
      setError(
        err.response?.data?.message || 'Failed to deposit funds. Please try again.'
      );
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="deposit-form">
      <h3>Deposit Funds</h3>
      <form onSubmit={handleSubmit}>
        <div>
          <label htmlFor="deposit-amount">Amount ($)</label>
          <input
            id="deposit-amount"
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
          {isLoading ? 'Processing...' : 'Deposit'}
        </button>
      </form>
    </div>
  );
};