import axios from 'axios';
import type {
  DepositRequest,
  DepositResponse,
  PaymentRequest,
  PaymentResponse,
  BalanceResponse,
  HistoryResponse,
} from '../types/wallet';

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

export const walletAPI = {
  deposit: async (request: DepositRequest): Promise<DepositResponse> => {
    const response = await api.post<DepositResponse>('/deposit', request);
    return response.data;
  },

  payment: async (request: PaymentRequest): Promise<PaymentResponse> => {
    const response = await api.post<PaymentResponse>('/payment', request);
    return response.data;
  },

  getBalance: async (): Promise<BalanceResponse> => {
    const response = await api.get<BalanceResponse>('/balance');
    return response.data;
  },

  getHistory: async (limit = 50, offset = 0): Promise<HistoryResponse> => {
    const response = await api.get<HistoryResponse>('/transactions', {
      params: { limit, offset },
    });
    return response.data;
  },
};