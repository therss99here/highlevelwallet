import React, { useEffect, useState } from 'react';
import { walletAPI } from '../services/api';
import type { Transaction } from '../types/wallet';
import { formatCurrency } from '../types/wallet';

interface TransactionHistoryProps {
  refreshTrigger?: number;
}

export const TransactionHistory: React.FC<TransactionHistoryProps> = ({
  refreshTrigger,
}) => {
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState('');

  const loadTransactions = async () => {
    setIsLoading(true);
    setError('');
    try {
      const response = await walletAPI.getHistory(50, 0);
      setTransactions(response.transactions);
    } catch (err: any) {
      setError('Failed to load transaction history');
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    loadTransactions();
  }, [refreshTrigger]);

  const formatDate = (dateString: string): string => {
    return new Date(dateString).toLocaleString();
  };

  if (isLoading) {
    return (
      <div className="transaction-history">
        <h3>Transaction History</h3>
        <p>Loading...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="transaction-history">
        <h3>Transaction History</h3>
        <div className="error">{error}</div>
      </div>
    );
  }

  return (
    <div className="transaction-history">
      <h3>Transaction History</h3>
      {transactions.length === 0 ? (
        <p>No transactions yet</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Type</th>
              <th>Amount</th>
              <th>Date</th>
            </tr>
          </thead>
          <tbody>
            {transactions.map((transaction) => (
              <tr key={transaction.id}>
                <td className={transaction.type}>
                  {transaction.type === 'deposit' ? 'Deposit' : 'Payment'}
                </td>
                <td>{formatCurrency(transaction.amount)}</td>
                <td>{formatDate(transaction.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
};