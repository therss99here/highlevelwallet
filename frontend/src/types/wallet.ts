export type TransactionType = 'deposit' | 'payment';

export interface Transaction {
  id: string;
  wallet_id: string;
  type: TransactionType;
  amount: number; // in cents
  created_at: string;
}

export interface Wallet {
  id: string;
  balance: number; // in cents
  created_at: string;
  updated_at: string;
}

export interface DepositRequest {
  amount: number; // in cents
}

export interface DepositResponse {
  transaction_id: string;
  new_balance: number; // in cents
}

export interface PaymentRequest {
  amount: number; // in cents
}

export interface PaymentResponse {
  transaction_id: string;
  new_balance: number; // in cents
}

export interface BalanceResponse {
  balance: number; // in cents
}

export interface HistoryResponse {
  transactions: Transaction[];
  total: number;
}

// Helper function to convert cents to dollars
export function centsToDollars(cents: number): number {
  return cents / 100;
}

// Helper function to convert dollars to cents
export function dollarsToCents(dollars: number): number {
  return Math.round(dollars * 100);
}

// Helper function to format currency
export function formatCurrency(cents: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
  }).format(centsToDollars(cents));
}