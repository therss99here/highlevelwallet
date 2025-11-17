import { useState, useEffect } from 'react';
import { BalanceDisplay } from './components/BalanceDisplay';
import { DepositForm } from './components/DepositForm';
import { PaymentForm } from './components/PaymentForm';
import { TransactionHistory } from './components/TransactionHistory';
import { walletAPI } from './services/api';
import './App.css';

function App() {
  const [balance, setBalance] = useState<number>(0);
  const [isLoadingBalance, setIsLoadingBalance] = useState(true);
  const [refreshTrigger, setRefreshTrigger] = useState(0);

  const loadBalance = async () => {
    setIsLoadingBalance(true);
    try {
      const response = await walletAPI.getBalance();
      setBalance(response.balance);
    } catch (err) {
      console.error('Failed to load balance:', err);
    } finally {
      setIsLoadingBalance(false);
    }
  };

  useEffect(() => {
    loadBalance();
  }, []);

  const handleTransactionSuccess = (newBalance: number) => {
    setBalance(newBalance);
    setRefreshTrigger((prev) => prev + 1);
  };

  return (
    <div className="app">
      <header>
        <h1>Virtual Wallet</h1>
      </header>
      <main>
        <div className="wallet-section">
          <BalanceDisplay balance={balance} isLoading={isLoadingBalance} />
          <div className="transaction-forms">
            <DepositForm
              onSuccess={handleTransactionSuccess}
              currentBalance={balance}
            />
            <PaymentForm
              onSuccess={handleTransactionSuccess}
              currentBalance={balance}
            />
          </div>
        </div>
        <TransactionHistory refreshTrigger={refreshTrigger} />
      </main>
    </div>
  );
}

export default App;