# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Telegram bot in Go 1.25. Library: [tgbotapi](https://github.com/go-telegram-bot-api/telegram-bot-api).

## Configuration

### 1. Get Telegram Bot Token
1. Open Telegram and find [@BotFather](https://t.me/BotFather)
2. Send `/newbot` command
3. Follow instructions to create a new bot
4. Copy the bot token (format: `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`)

### 2. Configure Environment Variables
Create `.env` file in project root:
```bash
TELEGRAM_BOT_TOKEN=your_bot_token_here
LOG_LEVEL=info
DEBUG=false

# Database configuration
DB_HOST=localhost
DB_PORT=3306
DB_NAME=botdb
DB_USER=botuser
DB_PASSWORD=botpassword
DB_ROOT_PASSWORD=rootpassword
```

**For Docker deployment:**
- `DB_HOST=mysql` (Docker service name)
- Other settings can use defaults

**For local development:**
- `DB_HOST=localhost`
- Ensure MySQL is running locally

### 3. Initialize Database
Database schema is created automatically from `scripts/init.sql` on first run.

## Development Commands

### Build
```bash
go build -o bin/bot cmd/bot/main.go
```

### Run
```bash
# Local run (requires MySQL running)
go run cmd/bot/main.go

# Docker run
docker-compose up -d --build
```

### Test
```bash
go test ./...
```

Run a single test:
```bash
go test -run TestName ./path/to/package
```

### Dependencies
```bash
# Install dependencies
go get github.com/go-telegram-bot-api/telegram-bot-api/v5
go get github.com/joho/godotenv

# Update dependencies
go mod tidy
```

## Architecture

### Project Structure
```
cmd/bot/main.go              - Entry point
internal/
  ├── config/                - Configuration (env variables)
  ├── handlers/              - Command and message handlers
  ├── services/              - Bot business logic
  ├── models/                - Data structures (User, UserState, Transaction)
  ├── repository/            - Data access layer (UserRepository, TransactionRepository)
  ├── database/              - MySQL database connection
  └── middleware/            - Middleware (logging, recovery)
pkg/logger/                  - Reusable logger
scripts/init.sql             - Database initialization SQL script
```

### Key Components

**Config** (internal/config): Loading environment variables - `TELEGRAM_BOT_TOKEN`, `LOG_LEVEL`, `DEBUG`, `DB_*`

**Handlers** (internal/handlers): Command handlers for `/start`, `/help`, text messages, callback buttons

**Services** (internal/services): Bot initialization, update processing, business logic

**Models** (internal/models): Data structures for bot states and custom types

**Database** (internal/database): MySQL connection, connection pool, basic database operations

**Repository** (internal/repository): Data access layer (UserRepository for user operations, TransactionRepository for transactions)

### User Interface

#### /start Command
When user sends `/start` command, the bot:
1. Extracts user information from `update.Message.From` (ID, Username, FirstName, LastName)
2. Creates or updates user record in database using `UserRepository.Create()`
3. Sends welcome message
4. Displays main keyboard with three buttons: "Занять", "Вернуть", "Баланс"

#### Main Keyboard

The bot provides a simple keyboard interface with three main buttons:

1. **"Занять" (Borrow)** - Record when someone borrows money from you
   - Bot asks for username of the borrower
   - Bot asks for the amount
   - Creates a transaction with you as recipient (`to`) and borrower as sender (`from`)

2. **"Вернуть" (Return)** - Record when you return money to someone
   - Bot asks for username of the creditor
   - Bot asks for the amount
   - Creates a transaction with you as sender (`from`) and creditor as recipient (`to`)

3. **"Баланс" (Balance)** - Check credit balance with all users
   - Bot returns a list with two columns: **User** and **Amount**
   - Each row shows: `Username | GetCreditBalance(currentUser, otherUser)`
   - Only shows users with non-zero balance
   - Positive amount = they owe you
   - Negative amount = you owe them

**Note:** Button labels are in Russian as per the target audience.

### Data Models

#### User Entity
The **User** entity represents a Telegram user in the system:

**Fields:**
- `ID` (int64) - Telegram User ID, unique user identifier (PRIMARY KEY)
- `Username` (string) - @username in Telegram, can be empty
- `CreatedAt` (time.Time) - Date of first interaction with the bot
- `UpdatedAt` (time.Time) - Date of last data update

**Important:** User ID is the only reliable identifier. Username can be absent or changed.

#### UserState Entity
The **UserState** entity stores the user's conversation state with the bot:

**Fields:**
- `UserID` (int64) - User ID (FOREIGN KEY to users.id)
- `State` (string) - Current state (e.g., "main_menu", "awaiting_input", "processing_request")
- `Data` (string) - Additional data in JSON format for context
- `UpdatedAt` (time.Time) - Time of last state change

**Usage:** For implementing finite state machines (FSM) and multi-step dialogs.

#### Transaction Entity
The **Transaction** entity represents a transaction between users:

**Fields:**
- `ID` (int64) - Unique transaction identifier (PRIMARY KEY, AUTO_INCREMENT)
- `From` (int64) - Sender user ID (FOREIGN KEY to users.id)
- `To` (int64) - Recipient user ID (FOREIGN KEY to users.id)
- `Amount` (decimal(8,2)) - Transaction amount (up to 999999.99)
- `Status` (enum) - Transaction status: `new`, `declined`, `completed`
- `CreatedAt` (time.Time) - Transaction creation date and time

**Statuses:**
- `new` - transaction created, awaiting processing
- `declined` - transaction declined
- `completed` - transaction successfully completed

### Repository Pattern

**UserRepository** provides methods:
- `Create(user)` - create/update user (upsert)
- `GetByID(id)` - get user by Telegram ID
- `GetState(userID)` - get current user state
- `SetState(state)` - set/update state
- `DeleteState(userID)` - delete state

**TransactionRepository** provides methods:
- `Create(transaction)` - create new transaction
- `GetByID(id)` - get transaction by ID
- `UpdateStatus(id, status)` - update transaction status
- `GetUserTransactions(userID)` - get all user transactions
- `GetCreditBalance(from, to)` - calculate credit balance between two users

### Service Layer

**UserService** provides business logic for user operations:

**Methods:**
- `CreateUser(id, username, firstName, lastName)` - creates or updates a user with validation:
  - Validates user ID > 0
  - Normalizes username (removes @ prefix, trims whitespace)
  - Trims whitespace from firstName and lastName
  - Creates or updates user in database (upsert)

**Future enhancements:**
- User search with fuzzy matching
- User analytics and statistics

**TransactionService** provides business logic for transactions:

**Methods:**
- `CreateTransaction(from, to, amount)` - creates a new transaction with status `completed`, validates amount > 0, checks if users exist
- `GetCreditBalance(from, to) decimal(8,2)` - calculates credit balance between two users:
  - Returns credit balance showing how much `to` owes to `from`
  - Formula: `SUM(amount) WHERE from_user_id = to AND to_user_id = from AND status = 'completed' - SUM(amount) WHERE from_user_id = from AND to_user_id = to AND status = 'completed'`
  - Returns 0.00 if no completed transactions exist
  - Positive value = `to` owes money to `from` (from is creditor)
  - Negative value = `from` owes money to `to` (from is debtor)
- `GetAllBalances(userID)` - returns map of all users with non-zero balances

**Business Rules:**
- Amount must be positive (> 0)
- Both users must exist in the system
- Only transactions with status `completed` are counted in balance
- Balance is directional: `GetCreditBalance(A, B)` = -`GetCreditBalance(B, A)`

### Logging
Use `log/slog` or `logrus` for structured logging (Debug, Info, Warn, Error)

### Error Handling
- Centralized panic handling via middleware
- Graceful shutdown on SIGINT/SIGTERM
- Retry mechanism for critical operations

### Environment Variables
```
TELEGRAM_BOT_TOKEN - bot token
LOG_LEVEL         - debug|info|warn|error
DEBUG             - true|false

# Database
DB_HOST           - MySQL host (default: mysql)
DB_PORT           - MySQL port (default: 3306)
DB_NAME           - database name (default: botdb)
DB_USER           - database user (default: botuser)
DB_PASSWORD       - database password (default: botpassword)
DB_ROOT_PASSWORD  - MySQL root password (for docker-compose only)
```

## Docker Deployment

### Build Docker Image
```bash
docker build -t old-pawnbroker-woman-bot:latest .
```

### Run with Docker
```bash
docker run -d \
  --name old-pawnbroker-woman-bot \
  --env-file .env \
  --restart unless-stopped \
  old-pawnbroker-woman-bot:latest
```

### Run with Docker Compose
```bash
# Start the bot
docker-compose up -d

# View logs
docker-compose logs -f bot

# Stop the bot
docker-compose down

# Rebuild and restart
docker-compose up -d --build
```

### Environment Configuration
Create `.env` file in the project root:
```
TELEGRAM_BOT_TOKEN=your_bot_token_here
LOG_LEVEL=info
DEBUG=false

# Database configuration
DB_NAME=botdb
DB_USER=botuser
DB_PASSWORD=botpassword
DB_ROOT_PASSWORD=rootpassword
```

### Database Management

**Connect to MySQL:**
```bash
# Via docker-compose
docker-compose exec mysql mysql -u botuser -p botdb

# Via local client
mysql -h localhost -P 3306 -u botuser -p botdb
```

**View logs:**
```bash
docker-compose logs -f mysql
```

**Backup and Restore:**
```bash
# Backup
docker-compose exec mysql mysqldump -u root -p botdb > backup.sql

# Restore
docker-compose exec -T mysql mysql -u root -p botdb < backup.sql
```

**Schema initialization:**
- Schema is automatically created from `scripts/init.sql` on first startup
- To reinitialize, remove volume: `docker-compose down -v`

### Database Usage in Code

**Connection initialization:**
```go
cfg := database.Config{
	Host:     os.Getenv("DB_HOST"),
	Port:     os.Getenv("DB_PORT"),
	User:     os.Getenv("DB_USER"),
	Password: os.Getenv("DB_PASSWORD"),
	DBName:   os.Getenv("DB_NAME"),
}

conn, err := database.NewConnection(cfg)
if err != nil {
	log.Fatal(err)
}
defer conn.Close()
```

**Working with users via Repository:**
```go
// Create repository
userRepo := repository.NewUserRepository(conn.DB)

// Save/update user
user := &models.User{
	ID:        update.Message.From.ID,
	Username:  update.Message.From.UserName,
	FirstName: update.Message.From.FirstName,
	LastName:  update.Message.From.LastName,
}
err := userRepo.Create(user)

// Get user
user, err := userRepo.GetByID(12345)

// State management
state := &models.UserState{
	UserID: 12345,
	State:  "awaiting_input",
	Data:   `{"step": 1, "context": "registration"}`,
}
err := userRepo.SetState(state)

currentState, err := userRepo.GetState(12345)
```
