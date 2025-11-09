# Quick Start Guide

## Step 1: Install Dependencies

```bash
go mod download
```

Or simply run:
```bash
go mod tidy
```

## Step 2: Set Up PostgreSQL Database

### Option A: Using `createdb` command (macOS/Linux)
```bash
createdb transfers_db
```

### Option B: Using `psql` command
```bash
# Login to PostgreSQL
psql -U postgres

# Create the database
CREATE DATABASE transfers_db;

# Exit psql
\q
```

### Option C: One-line command
```bash
psql -U postgres -c "CREATE DATABASE transfers_db;"
```

**Note**: If your PostgreSQL user requires a password, you'll be prompted. If you're using a different user (not `postgres`), replace `postgres` with your username.

## Step 3: Configure Database Connection (Optional)

The application has default values, but you can override them with environment variables:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=transfers_db
export DB_SSLMODE=disable
export PORT=8080
```

**Default values:**
- `DB_HOST`: localhost
- `DB_PORT`: 5432
- `DB_USER`: postgres
- `DB_PASSWORD`: postgres
- `DB_NAME`: transfers_db
- `PORT`: 8080

## Step 4: Run the Application

```bash
go run main.go
```

You should see:
```
Successfully connected to database
Database migrations completed successfully
Server starting on port 8080
```

The application will automatically:
- Connect to PostgreSQL
- Create the necessary tables (accounts and transactions)
- Start the HTTP server on port 8080

## Step 5: Test the Application

### Create an account
```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"account_id": 123, "initial_balance": "1000.00"}'
```

### Get account balance
```bash
curl http://localhost:8080/accounts/123
```

### Create another account
```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"account_id": 456, "initial_balance": "500.00"}'
```

### Transfer money between accounts
```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "source_account_id": 123,
    "destination_account_id": 456,
    "amount": "250.50"
  }'
```

### Verify balances after transfer
```bash
curl http://localhost:8080/accounts/123  # Should be 749.50
curl http://localhost:8080/accounts/456  # Should be 750.50
```

## Database Schema

The application automatically creates two tables:

### `accounts`
- `account_id` (BIGINT, PRIMARY KEY)
- `balance` (NUMERIC(20, 10))
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### `transactions`
- `transaction_id` (SERIAL, PRIMARY KEY)
- `source_account_id` (BIGINT, FOREIGN KEY)
- `destination_account_id` (BIGINT, FOREIGN KEY)
- `amount` (NUMERIC(20, 10))
- `status` (VARCHAR(20))
- `created_at` (TIMESTAMP)

All tables and indexes are created automatically when you run the application.

