# Virtual Wallet Application

A full-stack virtual wallet application built with Go (backend) and React + TypeScript (frontend), following feature-first clean architecture principles.

## Features

- **Deposit Funds**: Add money to your wallet
- **Make Payments**: Deduct funds from your wallet
- **View Transaction History**: See all past transactions with pagination
- **Check Current Balance**: View your current wallet balance in real-time
- **Business Rules Enforcement**:
  - All amounts must be positive
  - Balance cannot go negative (no overdrafts)
  - All monetary values stored and processed in integer cents (no floating-point precision issues)
  - Atomic transactions ensure data consistency

## Tech Stack

### Backend
- **Language**: Go 1.21+
- **Database**: PostgreSQL
- **Architecture**: Feature-first clean architecture
- **Database Access**: `database/sql` with manual queries
- **HTTP Server**: Standard library `net/http`

### Frontend
- **Framework**: React 18 with TypeScript
- **Build Tool**: Vite
- **HTTP Client**: Axios
- **Testing**: Vitest, React Testing Library

## Project Structure

```
highlevel/
├── backend/                 # Go backend application
│   ├── cmd/
│   │   └── server/         # Application entry point (main.go)
│   ├── internal/
│   │   ├── domain/         # Domain models and business logic
│   │   ├── repository/     # Data access layer (shared)
│   │   ├── service/        # Business logic services (feature-specific)
│   │   │   ├── deposit/
│   │   │   ├── payment/
│   │   │   ├── balance/
│   │   │   └── history/
│   │   ├── handler/        # HTTP handlers (feature-specific)
│   │   │   ├── deposit/
│   │   │   ├── payment/
│   │   │   ├── balance/
│   │   │   └── history/
│   │   ├── database/       # Database connection and migrations
│   │   │   └── migrations/
│   │   └── config/         # Configuration management
│   └── pkg/
│       └── errors/         # Custom error types
├── frontend/               # React frontend application
│   ├── src/
│   │   ├── components/    # React components
│   │   │   ├── BalanceDisplay.tsx
│   │   │   ├── DepositForm.tsx
│   │   │   ├── PaymentForm.tsx
│   │   │   └── TransactionHistory.tsx
│   │   ├── services/      # API client
│   │   ├── types/         # TypeScript type definitions
│   │   ├── App.tsx        # Main app component
│   │   └── main.tsx       # Entry point
│   └── tests/             # Test files
├── go.mod                 # Go module definition
└── README.md              # This file
```

## Prerequisites

- **Go** 1.21 or higher
- **Node.js** 18+ and npm
- **PostgreSQL** 12+ (local installation)

## Setup Instructions

### 1. Database Setup

Create a PostgreSQL database:

```bash
# Connect to PostgreSQL (replace 'your_username' with your PostgreSQL user)
psql -U your_username -d postgres

# Create the database
CREATE DATABASE walletdb;

# Exit psql
\q
```

### 2. Backend Setup

```bash
# Navigate to project root
cd /Users/buddi/workshop/highlevel

# Install Go dependencies (if not already done)
go mod tidy

# Set environment variables
export DB_USER=your_postgres_username
export DB_PASSWORD=your_postgres_password
export DB_NAME=walletdb
export DB_HOST=localhost
export DB_PORT=5432
export DB_SSLMODE=disable
export PORT=8080

# Run the server
go run ./backend/cmd/server/main.go
```

The backend will:
- Connect to PostgreSQL
- Run database migrations automatically
- Start the HTTP server on port 8080

**Note**: Make sure to replace `your_postgres_username` and `your_postgres_password` with your actual PostgreSQL credentials.

### 3. Frontend Setup

```bash
# Navigate to frontend directory
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

The frontend will start on `http://localhost:3000` and proxy API requests to `http://localhost:8080`.

## Running the Application

You need **two terminals** running simultaneously:

**Terminal 1 - Backend:**
```bash
cd /Users/buddi/workshop/highlevel
export DB_USER=your_username DB_PASSWORD=your_password DB_NAME=walletdb
go run ./backend/cmd/server/main.go
```

**Terminal 2 - Frontend:**
```bash
cd /Users/buddi/workshop/highlevel/frontend
npm run dev
```

Then open `http://localhost:3000` in your browser.

## API Endpoints

All endpoints are prefixed with `/api`.

### Get Balance
```http
GET /api/balance
```

**Response:**
```json
{
  "balance": 10000
}
```
Balance is returned in cents (integer).

### Deposit Funds
```http
POST /api/deposit
Content-Type: application/json

{
  "amount": 10000
}
```

**Response:**
```json
{
  "transaction_id": "uuid",
  "new_balance": 10000
}
```

**Error Cases:**
- `400 Bad Request`: Invalid amount (must be > 0)

### Make Payment
```http
POST /api/payment
Content-Type: application/json

{
  "amount": 5000
}
```

**Response:**
```json
{
  "transaction_id": "uuid",
  "new_balance": 5000
}
```

**Error Cases:**
- `400 Bad Request`: Invalid amount or insufficient balance

### Get Transaction History
```http
GET /api/transactions?limit=50&offset=0
```

**Query Parameters:**
- `limit` (optional): Number of transactions to return (default: 50)
- `offset` (optional): Number of transactions to skip (default: 0)

**Response:**
```json
{
  "transactions": [
    {
      "id": "uuid",
      "wallet_id": "uuid",
      "type": "deposit",
      "amount": 10000,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 1
}
```

## Testing

### Backend Tests

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/service/deposit/...
go test ./internal/service/payment/...
```

### Frontend Tests

```bash
cd frontend
npm test
```

### Manual API Testing

Test the APIs using curl:

```bash
# Get balance
curl http://localhost:8080/api/balance

# Deposit $100.00 (10000 cents)
curl -X POST http://localhost:8080/api/deposit \
  -H "Content-Type: application/json" \
  -d '{"amount": 10000}'

# Make payment of $30.00 (3000 cents)
curl -X POST http://localhost:8080/api/payment \
  -H "Content-Type: application/json" \
  -d '{"amount": 3000}'

# Get transaction history
curl http://localhost:8080/api/transactions
```

## Architecture

### Backend Architecture

The backend follows **feature-first clean architecture**:

1. **Domain Layer** (`internal/domain/`): Core business entities and validation logic
2. **Repository Layer** (`internal/repository/`): Data access abstraction (shared across features)
3. **Service Layer** (`internal/service/`): Business logic organized by feature
4. **Handler Layer** (`internal/handler/`): HTTP request/response handling

### Key Design Decisions

- **Integer Cents**: All monetary values are stored and processed as `int64` cents to avoid floating-point precision issues
- **Atomic Transactions**: Database transactions ensure balance updates and transaction records are created atomically
- **No Overdrafts**: Business logic enforces that balance cannot go negative
- **Shared Repository**: Repository layer is shared, but services are feature-specific

## Database Schema

### Wallets Table
```sql
CREATE TABLE wallets (
    id UUID PRIMARY KEY,
    balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### Transactions Table
```sql
CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    wallet_id UUID NOT NULL REFERENCES wallets(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('deposit', 'payment')),
    amount BIGINT NOT NULL CHECK (amount > 0),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

## Environment Variables

### Backend Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_USER` | `buddi` | PostgreSQL username |
| `DB_PASSWORD` | `postgres` | PostgreSQL password |
| `DB_NAME` | `walletdb` | Database name |
| `DB_HOST` | `localhost` | Database host |
| `DB_PORT` | `5432` | Database port |
| `DB_SSLMODE` | `disable` | SSL mode |
| `PORT` | `8080` | HTTP server port |

## Development

### Building for Production

**Backend:**
```bash
go build -o bin/server ./backend/cmd/server/main.go
```

**Frontend:**
```bash
cd frontend
npm run build
```

The built frontend will be in `frontend/dist/`.

## Troubleshooting

### Backend Issues

**Database connection errors:**
- Verify PostgreSQL is running: `pg_isready`
- Check environment variables are set correctly
- Ensure database `walletdb` exists
- Verify user has permissions to access the database

**Migration errors:**
- Ensure migration file exists at `backend/internal/database/migrations/001_init.sql`
- Check file permissions

### Frontend Issues

**White screen:**
- Check browser console for errors
- Verify backend is running on port 8080
- Check network tab for failed API requests

**API connection errors:**
- Ensure backend server is running
- Verify CORS is enabled (should be automatic)
- Check proxy configuration in `vite.config.ts`

## License

This project is for educational purposes.

## Contributing

This is a demonstration project showcasing clean architecture principles and best practices for building a virtual wallet system.

