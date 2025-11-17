import React from 'react';
import { formatCurrency } from '../types/wallet';

interface BalanceDisplayProps {
  balance: number; // in cents
  isLoading?: boolean;
}

export const BalanceDisplay: React.FC<BalanceDisplayProps> = ({
  balance,
  isLoading = false,
}) => {
  if (isLoading) {
    return (
      <div className="balance-display">
        <h2>Current Balance</h2>
        <p>Loading...</p>
      </div>
    );
  }

  return (
    <div className="balance-display">
      <h2>Current Balance</h2>
      <p className="balance-amount">{formatCurrency(balance)}</p>
    </div>
  );
};