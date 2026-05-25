# Low-Level Design Document (LLD)
## Crypto Clearing & Settlement Engine

**Version:** 1.0
**Author:** Sathvik Allundi
**Last Updated:** 2026-05-25
**Tech Stack:** Golang 1.22+ · PostgreSQL 16 · Docker · Kubernetes · REST API

---

## Table of Contents

1. [System Overview](#1-system-overview)
2. [Architecture Design](#2-architecture-design)
3. [Data Model & Schema](#3-data-model--schema)
4. [Component Design](#4-component-design)
5. [API Specification](#5-api-specification)
6. [Core Algorithms](#6-core-algorithms)
7. [Repository Structure](#7-repository-structure)
8. [Deployment Architecture](#8-deployment-architecture)
9. [Testing Strategy](#9-testing-strategy)
10. [Observability & Monitoring](#10-observability--monitoring)
11. [Implementation Guidelines](#11-implementation-guidelines)

---

## 1. System Overview

### 1.1 Purpose

A backend microservice simulating the complete trade lifecycle of a digital asset exchange:
- Order ingestion and validation
- Price-time priority matching
- Position netting
- Double-entry ledger settlement
- Balance reconciliation

### 1.2 Key Features

```mermaid
mindmap
  root((Clearing Engine))
    Order Management
      REST API
      Validation
      Order Book
      Cancellation
    Matching Engine
      Price-Time Priority
      Partial Fills
      Trade Creation
    Settlement
      Position Netting
      Double-Entry Ledger
      ACID Transactions
    Data Layer
      PostgreSQL
      Migrations
      Audit Trail
```

### 1.3 System Boundaries

```mermaid
graph TB
    subgraph "In Scope"
        A[REST API Endpoints]
        B[Order Matching]
        C[Position Netting]
        D[Settlement Service]
        E[PostgreSQL Ledger]
        F[Docker/K8s Deploy]
    end

    subgraph "Out of Scope"
        G[Blockchain Integration]
        H[Real Market Data]
        I[OAuth/Auth]
        J[HFT Optimizations]
        K[Multi-Region]
        L[Frontend UI]
    end

    style A fill:#90EE90
    style B fill:#90EE90
    style C fill:#90EE90
    style D fill:#90EE90
    style E fill:#90EE90
    style F fill:#90EE90
    style G fill:#FFB6C1
    style H fill:#FFB6C1
    style I fill:#FFB6C1
    style J fill:#FFB6C1
    style K fill:#FFB6C1
    style L fill:#FFB6C1
```

---

## 2. Architecture Design

### 2.1 High-Level Architecture

```mermaid
graph TD
    Client[Client<br/>curl/Postman/API Consumer]

    subgraph "Clearing Engine Microservice"
        API[API Layer<br/>Gin Router · Validation · Serialization]
        MW[Middleware<br/>Logger · Recovery · CORS]

        subgraph "Business Logic"
            Engine[Matching Engine<br/>Order Book · Price-Time Priority]
            Netting[Netting Service<br/>Position Aggregation]
            Settlement[Settlement Service<br/>Double-Entry · ACID]
        end

        Store[Store/Repository Layer<br/>All DB Access · Query Isolation]
    end

    DB[(PostgreSQL 16<br/>orders · trades<br/>ledger_entries · accounts)]

    Client -->|HTTP REST| API
    API --> MW
    MW --> Engine
    Engine --> Netting
    Netting --> Settlement
    Settlement --> Store
    Engine --> Store
    API --> Store
    Store -->|pgx driver| DB

    style API fill:#87CEEB
    style Engine fill:#FFD700
    style Netting fill:#FFD700
    style Settlement fill:#FFD700
    style Store fill:#98FB98
    style DB fill:#DDA0DD
```

### 2.2 Layer Responsibilities

| Layer | Components | Responsibilities |
|---|---|---|
| **Presentation** | API Handlers, Middleware | HTTP routing, validation, serialization, logging, error handling |
| **Business Logic** | Matching Engine, Netting, Settlement | Order matching, position calculation, ledger writes |
| **Data Access** | Store interfaces, PostgreSQL | CRUD operations, transactions, query optimization |
| **Infrastructure** | Docker, Kubernetes, Migrations | Deployment, scaling, database schema management |

### 2.3 Complete Trade Lifecycle

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API Handler
    participant V as Validator
    participant E as Matching Engine
    participant OB as Order Book
    participant N as Netting Service
    participant S as Settlement Service
    participant Store as Store Layer
    participant DB as PostgreSQL

    Note over C,DB: Phase 1: Order Submission
    C->>API: POST /api/v1/orders {buy BTC-USD}
    API->>V: Validate(order)
    V-->>API: Valid
    API->>Store: InsertOrder(order)
    Store->>DB: INSERT INTO orders
    DB-->>Store: order_id
    Store-->>API: Order{status=OPEN}

    Note over C,DB: Phase 2: Matching
    API->>E: TriggerMatch(order)
    E->>OB: GetOppositeOrders(symbol, side)
    OB->>Store: FetchRestingOrders()
    Store->>DB: SELECT * FROM orders WHERE...
    DB-->>Store: resting_orders[]
    Store-->>OB: resting_orders[]
    OB-->>E: sorted_orders[]

    E->>E: PriceTimeMatch()
    E->>Store: CreateTrade(buy_order, sell_order, qty, price)
    Store->>DB: INSERT INTO trades
    DB-->>Store: trade_id
    E->>Store: UpdateOrderStatus(filled_qty)
    Store->>DB: UPDATE orders SET filled_qty, status
    DB-->>Store: success
    Store-->>E: Trade{status=PENDING}
    E-->>API: MatchResult{trades[]}
    API-->>C: 201 {order_id, status, filled_qty}

    Note over C,DB: Phase 3: Settlement (Manual Trigger)
    C->>API: POST /api/v1/settlement/run
    API->>N: ComputeNetPositions()
    N->>Store: FetchPendingTrades()
    Store->>DB: SELECT * FROM trades WHERE status=PENDING
    DB-->>Store: pending_trades[]
    Store-->>N: pending_trades[]
    N->>N: AggregateByParticipant()
    N-->>API: net_positions[]

    API->>S: Settle(net_positions)
    S->>DB: BEGIN TRANSACTION

    loop For each trade
        S->>Store: CreateLedgerEntries(4 entries)
        Store->>DB: INSERT INTO ledger_entries (4x)
        S->>Store: UpdateAccountBalance()
        Store->>DB: UPDATE accounts SET balance
        S->>Store: MarkTradeSettled()
        Store->>DB: UPDATE trades SET status=SETTLED
    end

    S->>DB: COMMIT
    DB-->>S: success
    S-->>API: SettlementResult{settled_count, entries}
    API-->>C: 200 {settled_count, ledger_entries_written}
```

---

## 3. Data Model & Schema

### 3.1 Entity Relationship Diagram

```mermaid
erDiagram
    accounts ||--o{ orders : "places"
    accounts ||--o{ ledger_entries : "has"
    orders ||--o{ trades : "buy_order"
    orders ||--o{ trades : "sell_order"
    trades ||--o{ ledger_entries : "produces"

    accounts {
        uuid id PK
        varchar owner
        varchar asset
        numeric balance "NUMERIC(30,8)"
        timestamptz created_at
    }

    orders {
        uuid id PK
        uuid account_id FK
        varchar symbol
        enum side "buy|sell"
        enum type "limit|market"
        numeric price "NUMERIC(30,8)"
        numeric quantity "NUMERIC(30,8)"
        numeric filled_qty "NUMERIC(30,8)"
        enum status "OPEN|PARTIAL|FILLED|CANCELLED"
        timestamptz created_at
    }

    trades {
        uuid id PK
        uuid buy_order_id FK
        uuid sell_order_id FK
        varchar symbol
        numeric price "NUMERIC(30,8)"
        numeric quantity "NUMERIC(30,8)"
        enum status "PENDING|SETTLED|FAILED"
        timestamptz executed_at
        timestamptz settled_at
    }

    ledger_entries {
        uuid id PK
        uuid trade_id FK
        uuid account_id FK
        enum entry_type "DEBIT|CREDIT"
        varchar asset
        numeric amount "NUMERIC(30,8)"
        numeric balance_before "NUMERIC(30,8)"
        numeric balance_after "NUMERIC(30,8)"
        timestamptz created_at
    }
```

### 3.2 Table Definitions

#### accounts

| Column | Type | Constraint | Description |
|---|---|---|---|
| `id` | `UUID` | PK | Unique account identifier |
| `owner` | `VARCHAR(100)` | NOT NULL | Display name or user ID |
| `asset` | `VARCHAR(20)` | NOT NULL | Asset symbol e.g. BTC, USD |
| `balance` | `NUMERIC(30,8)` | NOT NULL, >= 0 | Current available balance |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | Account creation time |

**Indexes:**
- `idx_accounts_owner_asset` UNIQUE (owner, asset)

**SQL:**
```sql
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner VARCHAR(100) NOT NULL,
    asset VARCHAR(20) NOT NULL,
    balance NUMERIC(30,8) NOT NULL CHECK (balance >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(owner, asset)
);

CREATE INDEX idx_accounts_owner_asset ON accounts(owner, asset);
```

#### orders

| Column | Type | Constraint | Description |
|---|---|---|---|
| `id` | `UUID` | PK | Unique order identifier |
| `account_id` | `UUID` | FK → accounts | Order owner |
| `symbol` | `VARCHAR(20)` | NOT NULL | Trading pair e.g. BTC-USD |
| `side` | `ENUM` | buy \| sell | Order direction |
| `type` | `ENUM` | limit \| market | Order type (v1: limit only) |
| `price` | `NUMERIC(30,8)` | NOT NULL | Limit price per unit |
| `quantity` | `NUMERIC(30,8)` | NOT NULL, > 0 | Total quantity requested |
| `filled_qty` | `NUMERIC(30,8)` | DEFAULT 0 | Quantity matched so far |
| `status` | `ENUM` | NOT NULL | OPEN \| PARTIAL \| FILLED \| CANCELLED |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | Submission time (priority key) |

**Indexes:**
- `idx_orders_symbol_side_status` (symbol, side, status)
- `idx_orders_created_at` (created_at)

**SQL:**
```sql
CREATE TYPE order_side AS ENUM ('buy', 'sell');
CREATE TYPE order_type AS ENUM ('limit', 'market');
CREATE TYPE order_status AS ENUM ('OPEN', 'PARTIAL', 'FILLED', 'CANCELLED');

CREATE TABLE orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id),
    symbol VARCHAR(20) NOT NULL,
    side order_side NOT NULL,
    type order_type NOT NULL,
    price NUMERIC(30,8) NOT NULL,
    quantity NUMERIC(30,8) NOT NULL CHECK (quantity > 0),
    filled_qty NUMERIC(30,8) NOT NULL DEFAULT 0,
    status order_status NOT NULL DEFAULT 'OPEN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_symbol_side_status ON orders(symbol, side, status);
CREATE INDEX idx_orders_created_at ON orders(created_at);
```

#### trades

| Column | Type | Constraint | Description |
|---|---|---|---|
| `id` | `UUID` | PK | Unique trade identifier |
| `buy_order_id` | `UUID` | FK → orders | Matched buy order |
| `sell_order_id` | `UUID` | FK → orders | Matched sell order |
| `symbol` | `VARCHAR(20)` | NOT NULL | Trading pair |
| `price` | `NUMERIC(30,8)` | NOT NULL | Execution price (resting order price) |
| `quantity` | `NUMERIC(30,8)` | NOT NULL | Matched quantity |
| `status` | `ENUM` | NOT NULL | PENDING \| SETTLED \| FAILED |
| `executed_at` | `TIMESTAMPTZ` | NOT NULL | Match execution timestamp |
| `settled_at` | `TIMESTAMPTZ` | NULLABLE | Settlement completion timestamp |

**Indexes:**
- `idx_trades_status` (status)
- `idx_trades_symbol` (symbol)

**SQL:**
```sql
CREATE TYPE trade_status AS ENUM ('PENDING', 'SETTLED', 'FAILED');

CREATE TABLE trades (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    buy_order_id UUID NOT NULL REFERENCES orders(id),
    sell_order_id UUID NOT NULL REFERENCES orders(id),
    symbol VARCHAR(20) NOT NULL,
    price NUMERIC(30,8) NOT NULL,
    quantity NUMERIC(30,8) NOT NULL,
    status trade_status NOT NULL DEFAULT 'PENDING',
    executed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    settled_at TIMESTAMPTZ
);

CREATE INDEX idx_trades_status ON trades(status);
CREATE INDEX idx_trades_symbol ON trades(symbol);
```

#### ledger_entries (append-only)

| Column | Type | Constraint | Description |
|---|---|---|---|
| `id` | `UUID` | PK | Unique entry identifier |
| `trade_id` | `UUID` | FK → trades | Source trade |
| `account_id` | `UUID` | FK → accounts | Account being credited or debited |
| `entry_type` | `ENUM` | NOT NULL | DEBIT \| CREDIT |
| `asset` | `VARCHAR(20)` | NOT NULL | Asset being moved |
| `amount` | `NUMERIC(30,8)` | NOT NULL, > 0 | Always positive; direction from `entry_type` |
| `balance_before` | `NUMERIC(30,8)` | NOT NULL | Account balance before this entry |
| `balance_after` | `NUMERIC(30,8)` | NOT NULL | Account balance after this entry |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | Immutable audit timestamp |

**Indexes:**
- `idx_ledger_account_id` (account_id)
- `idx_ledger_trade_id` (trade_id)

**SQL:**
```sql
CREATE TYPE entry_type AS ENUM ('DEBIT', 'CREDIT');

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trade_id UUID NOT NULL REFERENCES trades(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    entry_type entry_type NOT NULL,
    asset VARCHAR(20) NOT NULL,
    amount NUMERIC(30,8) NOT NULL CHECK (amount > 0),
    balance_before NUMERIC(30,8) NOT NULL,
    balance_after NUMERIC(30,8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_account_id ON ledger_entries(account_id);
CREATE INDEX idx_ledger_trade_id ON ledger_entries(trade_id);
```

**Invariant:** Every trade produces exactly **4 ledger entries** — 2 debits + 2 credits. Sum of all debits must always equal sum of all credits. Ledger entries are **never updated or deleted**.

### 3.3 Double-Entry Ledger Example

**Trade:** Alice sells 1 BTC to Bob at $50,000

| Account | Entry Type | Asset | Amount | Meaning |
|---|---|---|---|---|
| Alice (BTC) | DEBIT | BTC | 1.00000000 | Alice loses 1 BTC |
| Bob (BTC) | CREDIT | BTC | 1.00000000 | Bob gains 1 BTC |
| Bob (USD) | DEBIT | USD | 50000.00000000 | Bob pays $50,000 |
| Alice (USD) | CREDIT | USD | 50000.00000000 | Alice receives $50,000 |

```mermaid
graph LR
    subgraph "Trade: Alice sells 1 BTC to Bob at $50,000"
        T[Trade Record<br/>price: 50000<br/>quantity: 1.0<br/>status: PENDING]
    end

    subgraph "4 Ledger Entries"
        E1[Entry 1<br/>Alice BTC<br/>DEBIT 1.0]
        E2[Entry 2<br/>Bob BTC<br/>CREDIT 1.0]
        E3[Entry 3<br/>Bob USD<br/>DEBIT 50000]
        E4[Entry 4<br/>Alice USD<br/>CREDIT 50000]
    end

    subgraph "Balance Updates"
        B1[Alice BTC: 2.0 → 1.0]
        B2[Bob BTC: 0.0 → 1.0]
        B3[Bob USD: 100k → 50k]
        B4[Alice USD: 0 → 50k]
    end

    T --> E1
    T --> E2
    T --> E3
    T --> E4

    E1 --> B1
    E2 --> B2
    E3 --> B3
    E4 --> B4

    style E1 fill:#FFB6C1
    style E3 fill:#FFB6C1
    style E2 fill:#90EE90
    style E4 fill:#90EE90
```

---

## 4. Component Design

### 4.1 Order Book Structure

```mermaid
classDiagram
    class OrderBook {
        -symbol string
        -bids []Order
        -asks []Order
        -mu sync.RWMutex
        +AddOrder(order Order)
        +RemoveOrder(orderID uuid.UUID)
        +GetBestBid() Order
        +GetBestAsk() Order
        +GetDepth() Depth
    }

    class Order {
        +ID uuid.UUID
        +AccountID uuid.UUID
        +Symbol string
        +Side OrderSide
        +Type OrderType
        +Price decimal.Decimal
        +Quantity decimal.Decimal
        +FilledQty decimal.Decimal
        +Status OrderStatus
        +CreatedAt time.Time
    }

    class Depth {
        +Symbol string
        +Bids []PriceLevel
        +Asks []PriceLevel
    }

    class PriceLevel {
        +Price decimal.Decimal
        +Quantity decimal.Decimal
        +OrderCount int
    }

    OrderBook "1" --> "*" Order
    OrderBook "1" --> "1" Depth
    Depth "1" --> "*" PriceLevel
```

### 4.2 Matching Engine Flow

```mermaid
flowchart TD
    Start([New Order Arrives]) --> Validate{Valid Order?}
    Validate -->|No| Reject[Return Error]
    Validate -->|Yes| Persist[Persist to DB<br/>status = OPEN]

    Persist --> GetOpposite[Get Best Opposite<br/>Side Order]
    GetOpposite --> HasResting{Resting<br/>Order Exists?}

    HasResting -->|No| AddToBook[Add to Order Book]
    AddToBook --> Done([Return: OPEN])

    HasResting -->|Yes| CheckPrice{Price<br/>Compatible?}
    CheckPrice -->|No| AddToBook

    CheckPrice -->|Yes| CalcQty[qty = min<br/>incoming.remaining<br/>resting.remaining]

    CalcQty --> CreateTrade[Create Trade Record<br/>price = resting.price<br/>maker-taker model]

    CreateTrade --> UpdateFilled[Update filled_qty<br/>on both orders]

    UpdateFilled --> UpdateStatus[Update Order Status<br/>PARTIAL or FILLED]

    UpdateStatus --> RemoveIfFilled{Resting<br/>Order Filled?}
    RemoveIfFilled -->|Yes| RemoveResting[Remove from Book]
    RemoveIfFilled -->|No| KeepResting[Keep in Book]

    RemoveResting --> CheckIncoming{Incoming<br/>Fully Filled?}
    KeepResting --> CheckIncoming

    CheckIncoming -->|No| GetOpposite
    CheckIncoming -->|Yes| Return([Return: FILLED<br/>trades created])

    style Validate fill:#FFD700
    style CheckPrice fill:#FFD700
    style CreateTrade fill:#90EE90
    style UpdateStatus fill:#87CEEB
```

### 4.3 Settlement Service Architecture

```mermaid
graph TB
    subgraph "Settlement Service"
        Trigger[Settlement Trigger]
        Fetch[Fetch Pending Trades]
        Net[Position Netting]
        Validate[Validate Balances]

        subgraph "Transaction Scope"
            Begin[BEGIN TX]
            WriteLedger[Write Ledger Entries]
            UpdateBalances[Update Account Balances]
            MarkSettled[Mark Trades SETTLED]
            Commit[COMMIT TX]
        end

        Rollback[ROLLBACK on Error]
        Response[Return Result]
    end

    Trigger --> Fetch
    Fetch --> Net
    Net --> Validate
    Validate -->|Valid| Begin
    Validate -->|Invalid| Rollback
    Begin --> WriteLedger
    WriteLedger --> UpdateBalances
    UpdateBalances --> MarkSettled
    MarkSettled --> Commit
    Commit --> Response
    Rollback --> Response

    style Begin fill:#90EE90
    style Commit fill:#90EE90
    style Rollback fill:#FFB6C1
    style WriteLedger fill:#FFD700
```

---

## 5. API Specification

### 5.1 Base URL & Versioning

```
http://localhost:8080/api/v1
```

All endpoints are versioned under `/api/v1`. Port is configurable via `PORT` env var.

### 5.2 API Endpoints Reference

#### Account Endpoints

| Method | Path | Description | Request Body | Response |
|---|---|---|---|---|
| `POST` | `/api/v1/accounts` | Create account with initial balance | `{owner, asset, balance}` | `201 {id, owner, asset, balance}` |
| `GET` | `/api/v1/accounts/:id` | Get account details | - | `200 {id, owner, asset, balance}` |
| `GET` | `/api/v1/accounts/:id/ledger` | Get ledger entries (paginated) | Query: `?page=1&limit=50` | `200 {entries[], total}` |

#### Order Endpoints

| Method | Path | Description | Request Body | Response |
|---|---|---|---|---|
| `POST` | `/api/v1/orders` | Submit order (triggers matching) | `{account_id, symbol, side, type, price, quantity}` | `201 {id, status, filled_qty}` |
| `GET` | `/api/v1/orders/:id` | Get order details | - | `200 {id, status, filled_qty, trades[]}` |
| `DELETE` | `/api/v1/orders/:id` | Cancel OPEN/PARTIAL order | - | `200 {id, status: CANCELLED}` |
| `GET` | `/api/v1/orderbook/:symbol` | Get current order book depth | - | `200 {symbol, bids[], asks[]}` |

#### Trade & Settlement Endpoints

| Method | Path | Description | Request Body | Response |
|---|---|---|---|---|
| `GET` | `/api/v1/trades` | List trades | Query: `?symbol=BTC-USD&status=PENDING` | `200 {trades[]}` |
| `POST` | `/api/v1/settlement/run` | Trigger settlement for PENDING trades | `{}` | `200 {settled_count, ledger_entries_written}` |
| `GET` | `/api/v1/settlement/:trade_id` | Get settlement details | - | `200 {trade, ledger_entries[]}` |

#### System Endpoints

| Method | Path | Description | Response |
|---|---|---|---|
| `GET` | `/health` | Health check (liveness/readiness) | `200 {status: ok, db: ok, uptime}` |
| `GET` | `/metrics` | Basic metrics | `200 {orders_total, trades_total, settlement_lag_ms}` |

### 5.3 Sample Request/Response Examples

#### POST /api/v1/orders

**Request:**
```json
{
  "account_id": "550e8400-e29b-41d4-a716-446655440000",
  "symbol": "BTC-USD",
  "side": "buy",
  "type": "limit",
  "price": "50000.00",
  "quantity": "0.5"
}
```

**Response 201 Created:**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "account_id": "550e8400-e29b-41d4-a716-446655440000",
  "symbol": "BTC-USD",
  "side": "buy",
  "type": "limit",
  "price": "50000.00",
  "quantity": "0.5",
  "filled_qty": "0.0",
  "status": "OPEN",
  "created_at": "2025-01-15T10:00:00Z"
}
```

---

## 6. Core Algorithms

### 6.1 Price-Time Priority Matching Algorithm

**Pseudocode:**

```go
function Match(incomingOrder Order) []Trade {
    oppositeOrders := GetOppositeOrders(incomingOrder.symbol, incomingOrder.side)

    // Sort by price-time priority
    if incomingOrder.side == BUY {
        sort oppositeOrders by (price ASC, created_at ASC)
    } else {
        sort oppositeOrders by (price DESC, created_at ASC)
    }

    trades := []Trade{}

    for _, restingOrder := range oppositeOrders {
        if !IsPriceCompatible(incomingOrder, restingOrder) {
            break
        }

        matchQty := min(incomingOrder.remaining, restingOrder.remaining)
        execPrice := restingOrder.price  // Maker price

        trade := CreateTrade(
            buyOrder: if incomingOrder.side == BUY then incomingOrder else restingOrder,
            sellOrder: if incomingOrder.side == SELL then incomingOrder else restingOrder,
            price: execPrice,
            quantity: matchQty
        )

        trades.append(trade)

        UpdateOrderFilledQty(incomingOrder, matchQty)
        UpdateOrderFilledQty(restingOrder, matchQty)

        if restingOrder.remaining == 0 {
            RemoveFromOrderBook(restingOrder)
        }

        if incomingOrder.remaining == 0 {
            break
        }
    }

    return trades
}
```

### 6.2 Settlement Transaction Flow

**Pseudocode:**

```go
function Settle() SettlementResult {
    pendingTrades := FetchPendingTrades()
    netPositions := ComputeNetPositions(pendingTrades)

    tx := BeginTransaction()

    try {
        for _, trade := range pendingTrades {
            // Validate balances before writing
            if !ValidateBalances(trade) {
                throw InsufficientBalanceError
            }

            // Create 4 ledger entries per trade
            entries := CreateLedgerEntries(trade)

            for _, entry := range entries {
                InsertLedgerEntry(tx, entry)
                UpdateAccountBalance(tx, entry.account_id, entry.amount, entry.entry_type)
            }

            // Verify double-entry invariant
            if !VerifyInvariant(entries) {
                throw InvariantViolationError
            }

            UpdateTradeStatus(tx, trade.id, SETTLED)
        }

        CommitTransaction(tx)
        return SettlementResult{settled_count: len(pendingTrades)}

    } catch error {
        RollbackTransaction(tx)
        LogError(error)
        return SettlementResult{failed_count: len(pendingTrades)}
    }
}
```

---

## 7. Repository Structure

### 7.1 Complete Directory Tree

```
clearing-engine/
├── cmd/
│   └── server/
│       └── main.go                  # Entry point
├── internal/
│   ├── api/
│   │   ├── handler/
│   │   │   ├── account_handler.go
│   │   │   ├── order_handler.go
│   │   │   ├── trade_handler.go
│   │   │   └── settlement_handler.go
│   │   ├── middleware/
│   │   │   ├── logger.go
│   │   │   ├── recovery.go
│   │   │   └── cors.go
│   │   └── router.go
│   ├── engine/
│   │   ├── orderbook.go
│   │   ├── matcher.go
│   │   └── netting.go
│   ├── settlement/
│   │   ├── service.go
│   │   └── ledger.go
│   ├── store/
│   │   ├── postgres.go
│   │   ├── account_store.go
│   │   ├── order_store.go
│   │   ├── trade_store.go
│   │   └── ledger_store.go
│   └── models/
│       ├── models.go
│       ├── types.go
│       └── errors.go
├── migrations/
│   ├── 001_create_accounts.sql
│   ├── 002_create_orders.sql
│   ├── 003_create_trades.sql
│   └── 004_create_ledger_entries.sql
├── tests/
│   ├── unit/
│   │   ├── engine_test.go
│   │   ├── settlement_test.go
│   │   └── netting_test.go
│   └── integration/
│       ├── full_flow_test.go
│       ├── concurrent_test.go
│       └── atomicity_test.go
├── deploy/
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── k8s/
│       ├── namespace.yaml
│       ├── deployment.yaml
│       ├── service.yaml
│       ├── configmap.yaml
│       └── postgres.yaml
├── .env.example
├── .gitignore
├── Makefile
├── go.mod
├── go.sum
├── README.md
├── clearing-engine-design.md
└── lld.md
```

### 7.2 File Responsibilities

| File/Directory | Responsibility |
|---|---|
| `cmd/server/main.go` | Application entry point, dependency wiring, HTTP server startup |
| `internal/api/handler/` | HTTP request handlers, input validation, response serialization |
| `internal/api/middleware/` | Request logging, panic recovery, CORS headers |
| `internal/api/router.go` | Gin route registration, middleware chain setup |
| `internal/engine/orderbook.go` | In-memory order book, bid/ask management |
| `internal/engine/matcher.go` | Price-time priority matching algorithm |
| `internal/engine/netting.go` | Position aggregation before settlement |
| `internal/settlement/service.go` | Settlement orchestration, transaction management |
| `internal/settlement/ledger.go` | Double-entry ledger write logic |
| `internal/store/postgres.go` | PostgreSQL connection pool, health checks |
| `internal/store/*_store.go` | CRUD operations for each entity |
| `internal/models/` | Domain models, enums, custom errors |
| `migrations/` | SQL migration files (golang-migrate) |
| `tests/unit/` | Unit tests for business logic |
| `tests/integration/` | End-to-end tests with testcontainers |
| `deploy/` | Docker and Kubernetes deployment configs |

---

## 8. Deployment Architecture

### 8.1 Docker Compose (Local Development)

```yaml
version: "3.9"
services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_NAME=clearing
      - DB_USER=clearing
      - DB_PASSWORD=secret
    depends_on:
      postgres:
        condition: service_healthy

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: clearing
      POSTGRES_USER: clearing
      POSTGRES_PASSWORD: secret
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U clearing"]
      interval: 5s
      timeout: 5s
      retries: 5
```

### 8.2 Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: clearing-engine
  namespace: clearing-engine
spec:
  replicas: 2
  selector:
    matchLabels:
      app: clearing-engine
  template:
    metadata:
      labels:
        app: clearing-engine
    spec:
      containers:
      - name: clearing-engine
        image: clearing-engine:local
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          valueFrom:
            configMapKeyRef:
              name: clearing-config
              key: DB_HOST
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: clearing-secret
              key: DB_PASSWORD
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

---

## 9. Testing Strategy

### 9.1 Test Coverage Targets

| Layer | Target Coverage | Test Type |
|---|---|---|
| Business Logic (engine, settlement) | > 80% | Unit tests |
| API Handlers | > 70% | Integration tests |
| Store Layer | > 75% | Integration tests |
| Overall | > 75% | Combined |

### 9.2 Key Test Scenarios

| Test Category | Test Case | Expected Outcome |
|---|---|---|
| **Happy Path** | Full match | 1 trade, 4 ledger entries, balances correct |
| | Partial fill | Order PARTIAL, trade for available qty |
| **Edge Cases** | No match (price gap) | Both orders remain OPEN |
| | Cancel mid-fill | PARTIAL order cancelled, removed from book |
| **Error Handling** | Negative balance | Settlement FAILED, transaction rolled back |
| | DB connection lost | Graceful error, no data corruption |
| **Concurrency** | Concurrent orders | No race conditions, correct final state |
| **Invariants** | Ledger balance | SUM(credits) == SUM(debits) |

---

## 10. Observability & Monitoring

### 10.1 Structured Logging

All logs emitted as JSON via Go's `slog` package:

```json
{
  "time": "2025-01-15T10:00:00.123Z",
  "level": "INFO",
  "request_id": "uuid-req-1",
  "handler": "PlaceOrder",
  "duration_ms": 12,
  "order_id": "uuid-order-1",
  "symbol": "BTC-USD",
  "matched_trades": 1
}
```

### 10.2 Health & Metrics Endpoints

| Endpoint | Returns | Used For |
|---|---|---|
| `GET /health` | `{status: ok, db: ok, uptime}` | K8s liveness + readiness probes |
| `GET /metrics` | `{orders_total, trades_total, settlement_lag_ms}` | Operational visibility |

---

## 11. Implementation Guidelines

### 11.1 Development Workflow

1. **Phase 1:** Database schema + migrations
2. **Phase 2:** Store layer + unit tests
3. **Phase 3:** Matching engine + netting
4. **Phase 4:** Settlement service
5. **Phase 5:** REST API handlers
6. **Phase 6:** Docker + Kubernetes deployment
7. **Phase 7:** Documentation + polish

### 11.2 Code Quality Standards

- **Go version:** 1.22+
- **Linting:** golangci-lint
- **Testing:** go test -race ./...
- **Coverage:** > 75% overall
- **Documentation:** Godoc comments on all exported functions

### 11.3 Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `clearing` | Database name |
| `DB_USER` | `clearing` | Database user |
| `DB_PASSWORD` | — | Database password (required) |
| `DB_MAX_CONNS` | `10` | Connection pool size |
| `LOG_LEVEL` | `info` | Log level: debug/info/warn/error |

---

## Summary

This Low-Level Design document provides a complete technical specification for the Crypto Clearing & Settlement Engine, including:

✅ **Complete architecture** with detailed Mermaid diagrams
✅ **Full database schema** with SQL DDL statements
✅ **Component designs** for all major services
✅ **API specifications** with request/response examples
✅ **Core algorithms** with pseudocode
✅ **Complete repository structure** with file responsibilities
✅ **Deployment architecture** for Docker and Kubernetes
✅ **Testing strategy** with coverage targets
✅ **Observability** with logging and monitoring
✅ **Implementation guidelines** for development workflow

This document serves as the **single source of truth** for implementation, maintenance, and future enhancements of the clearing engine system.

---

**Document Status:** Complete
**Ready for:** Implementation, Code Review, System Tuning
**Generated:** 2026-05-25 using AI-assisted design workflows
**Author:** Sathvik Allundi
