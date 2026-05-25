# Crypto Clearing & Settlement Engine

A backend microservice built in **Golang** that simulates the core trade lifecycle of a digital asset exchange — order matching, position netting, ledger settlement, and balance reconciliation — backed by a **PostgreSQL double-entry ledger** and deployed as a containerized service on **Kubernetes**.

> Built in ~3 days using AI-assisted development workflows (IBM Bob · Claude · GitHub Copilot).

---

## What This Project Demonstrates

| Skill | How |
|---|---|
| Golang backend engineering | All business logic, API, and DB access in Go |
| RESTful API design | 14 versioned endpoints with validation and error handling |
| Financial ledger systems | Double-entry bookkeeping, ACID settlement transactions |
| PostgreSQL schema design | Normalized schema, NUMERIC precision, append-only audit trail |
| Microservices architecture | Clean layered architecture: API → Engine → Ledger → Store |
| Kubernetes + Docker | Multi-stage Dockerfile, K8s manifests with probes and StatefulSet |
| Testing | Unit tests (Testify), integration tests (testcontainers-go), race detector |
| AI-accelerated delivery | IBM Bob scaffolded structure; Claude reviewed schema; Copilot on store layer |

---

## How It Works — In One Paragraph

A client submits a **buy or sell order** via REST API. The **matching engine** scans the opposite-side order book for a price-compatible resting order and creates a **trade** when one is found. Multiple pending trades are **netted** per participant before the **settlement service** opens a single PostgreSQL transaction, writes **4 immutable ledger entries** per trade (2 debits + 2 credits), updates account balances, and commits — guaranteeing the ledger always balances.

---

## Architecture

```mermaid
graph TD
    Client["Client\ncurl / Postman"]

    subgraph Service["Clearing Engine — Golang"]
        API["API Layer\nGin · Validation · JSON"]
        Engine["Matching Engine\nPrice-Time Priority · Partial Fills"]
        Netting["Netting Service\nPosition Aggregation"]
        Settlement["Settlement Service\nDouble-Entry · ACID Transactions"]
        Store["Store Layer\nAll DB Access via pgx"]
    end

    DB[("PostgreSQL 16\norders · trades · ledger_entries · accounts")]

    Client -->|HTTP REST| API
    API --> Engine --> Netting --> Settlement --> Store -->|pgx| DB
    API --> Store
```

---

## Prerequisites

| Tool | Version | Purpose |
|---|---|---|
| Go | 1.22+ | Build and run the service |
| Docker + Docker Compose | Latest | Local development environment |
| PostgreSQL | 16 (via Docker) | Database (no local install needed) |
| minikube | Latest | Kubernetes local cluster (optional) |
| kubectl | Latest | K8s CLI (optional) |
| make | Any | Convenience commands |
| [golang-migrate CLI](https://github.com/golang-migrate/migrate) | Latest | Run DB migrations |

---

## Quick Start

### Option A — Docker Compose (recommended, fastest)

```bash
# 1. Clone the repo
git clone https://github.com/yourusername/clearing-engine
cd clearing-engine

# 2. Set up environment
cp .env.example .env

# 3. Start the app and postgres
docker-compose up -d

# 4. Run migrations
make migrate

# 5. Verify the service is up
curl http://localhost:8080/health
```

Expected response:
```json
{ "status": "ok", "db": "ok", "uptime": "3s" }
```

### Option B — Run locally (Go installed)

```bash
# Start only postgres
docker-compose up -d postgres

# Run the service
make run

# In another terminal, run migrations
make migrate
```

### Option C — Kubernetes (minikube)

```bash
minikube start
eval $(minikube docker-env)
docker build -t clearing-engine:local .
kubectl apply -f deploy/k8s/
kubectl wait --for=condition=ready pod -l app=clearing-engine -n clearing-engine --timeout=60s
minikube service clearing-engine -n clearing-engine
```

---

## Testing the Full Trade Flow

This section walks through a **complete end-to-end scenario** you can run with `curl` to verify every layer of the system is working correctly.

### Scenario: Alice and Bob trade 1 BTC at $50,000

```
Alice: starts with 2 BTC, 0 USD
Bob:   starts with 0 BTC, 100,000 USD

Alice places a sell order: 1 BTC at $50,000
Bob   places a buy  order: 1 BTC at $50,000

Expected result:
  → 1 trade matched at $50,000
  → 4 ledger entries written on settlement
  → Alice ends with: 1 BTC, 50,000 USD
  → Bob   ends with: 1 BTC, 50,000 USD
```

---

### Step 1 — Create accounts

**Alice's BTC account:**
```bash
curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "alice",
    "asset": "BTC",
    "balance": "2.00000000"
  }' | jq .
```

Expected:
```json
{
  "id": "alice-btc-uuid",
  "owner": "alice",
  "asset": "BTC",
  "balance": "2.00000000",
  "created_at": "2025-01-15T10:00:00Z"
}
```

**Alice's USD account:**
```bash
curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "alice",
    "asset": "USD",
    "balance": "0.00000000"
  }' | jq .
```

**Bob's BTC account:**
```bash
curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "bob",
    "asset": "BTC",
    "balance": "0.00000000"
  }' | jq .
```

**Bob's USD account:**
```bash
curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "bob",
    "asset": "USD",
    "balance": "100000.00000000"
  }' | jq .
```

> Save the `id` values from each response — you'll need them for the next steps.

---

### Step 2 — Check the order book (should be empty)

```bash
curl -s http://localhost:8080/api/v1/orderbook/BTC-USD | jq .
```

Expected:
```json
{
  "symbol": "BTC-USD",
  "bids": [],
  "asks": []
}
```

---

### Step 3 — Alice places a sell order

```bash
curl -s -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "alice-btc-uuid",
    "symbol": "BTC-USD",
    "side": "sell",
    "type": "limit",
    "price": "50000.00",
    "quantity": "1.00000000"
  }' | jq .
```

Expected:
```json
{
  "id": "alice-order-uuid",
  "status": "OPEN",
  "symbol": "BTC-USD",
  "side": "sell",
  "price": "50000.00",
  "quantity": "1.00000000",
  "filled_qty": "0.00000000"
}
```

**Verify it appears in the order book:**
```bash
curl -s http://localhost:8080/api/v1/orderbook/BTC-USD | jq .
```

Expected:
```json
{
  "symbol": "BTC-USD",
  "bids": [],
  "asks": [
    { "price": "50000.00", "quantity": "1.00000000", "order_count": 1 }
  ]
}
```

---

### Step 4 — Bob places a matching buy order

```bash
curl -s -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "bob-usd-uuid",
    "symbol": "BTC-USD",
    "side": "buy",
    "type": "limit",
    "price": "50000.00",
    "quantity": "1.00000000"
  }' | jq .
```

Expected — the engine matches immediately:
```json
{
  "id": "bob-order-uuid",
  "status": "FILLED",
  "symbol": "BTC-USD",
  "side": "buy",
  "price": "50000.00",
  "quantity": "1.00000000",
  "filled_qty": "1.00000000"
}
```

**What just happened under the hood:**
```
Matching engine ran:
  bob.buy.price ($50,000) >= alice.ask.price ($50,000) → MATCH
  trade quantity = min(1.0, 1.0) = 1.0 BTC
  execution price = $50,000 (resting order / maker price)
  alice order → FILLED
  bob   order → FILLED
  trade record created with status = PENDING
```

**Verify the order book is now empty:**
```bash
curl -s http://localhost:8080/api/v1/orderbook/BTC-USD | jq .
# Expected: { "bids": [], "asks": [] }
```

---

### Step 5 — Inspect the trade

```bash
curl -s http://localhost:8080/api/v1/trades | jq .
```

Expected:
```json
[
  {
    "id": "trade-uuid",
    "symbol": "BTC-USD",
    "price": "50000.00",
    "quantity": "1.00000000",
    "status": "PENDING",
    "executed_at": "2025-01-15T10:00:05Z",
    "settled_at": null
  }
]
```

Note `status: PENDING` — the trade matched but balances haven't moved yet. Settlement is explicit.

---

### Step 6 — Run settlement

```bash
curl -s -X POST http://localhost:8080/api/v1/settlement/run | jq .
```

Expected:
```json
{
  "settled_count": 1,
  "failed_count": 0,
  "ledger_entries_written": 4,
  "duration_ms": 18
}
```

**What settlement wrote to the ledger:**

| Account | Entry Type | Asset | Amount |
|---|---|---|---|
| Alice (BTC) | DEBIT | BTC | 1.00000000 |
| Bob (BTC) | CREDIT | BTC | 1.00000000 |
| Bob (USD) | DEBIT | USD | 50000.00000000 |
| Alice (USD) | CREDIT | USD | 50000.00000000 |

---

### Step 7 — Verify final balances

**Alice:**
```bash
curl -s http://localhost:8080/api/v1/accounts/alice-btc-uuid | jq .balance
# Expected: "1.00000000"  (started with 2 BTC, sold 1)

curl -s http://localhost:8080/api/v1/accounts/alice-usd-uuid | jq .balance
# Expected: "50000.00000000"  (received $50,000)
```

**Bob:**
```bash
curl -s http://localhost:8080/api/v1/accounts/bob-btc-uuid | jq .balance
# Expected: "1.00000000"  (received 1 BTC)

curl -s http://localhost:8080/api/v1/accounts/bob-usd-uuid | jq .balance
# Expected: "50000.00000000"  (started with $100k, paid $50k)
```

---

### Step 8 — Inspect the audit trail

```bash
curl -s http://localhost:8080/api/v1/accounts/alice-btc-uuid/ledger | jq .
```

Expected:
```json
[
  {
    "id": "entry-uuid",
    "trade_id": "trade-uuid",
    "entry_type": "DEBIT",
    "asset": "BTC",
    "amount": "1.00000000",
    "balance_before": "2.00000000",
    "balance_after": "1.00000000",
    "created_at": "2025-01-15T10:00:06Z"
  }
]
```

The `balance_before` and `balance_after` columns make the audit trail **self-verifying** — you can reconstruct any account's full balance history from the ledger alone.

---

## Additional Test Scenarios

### Partial fill

Tests that the engine correctly handles quantity mismatches between orders.

```bash
# Alice sells 2 BTC
curl -s -X POST http://localhost:8080/api/v1/orders \
  -d '{ "account_id": "alice-btc-uuid", "symbol": "BTC-USD",
        "side": "sell", "type": "limit",
        "price": "50000.00", "quantity": "2.00000000" }' \
  -H "Content-Type: application/json" | jq .id
# Save as ALICE_ORDER_ID

# Bob only buys 0.5 BTC
curl -s -X POST http://localhost:8080/api/v1/orders \
  -d '{ "account_id": "bob-usd-uuid", "symbol": "BTC-USD",
        "side": "buy", "type": "limit",
        "price": "50000.00", "quantity": "0.50000000" }' \
  -H "Content-Type: application/json" | jq .status
# Expected: "FILLED"  (Bob's small order fully fills)

# Check Alice's order — should be PARTIAL
curl -s http://localhost:8080/api/v1/orders/$ALICE_ORDER_ID | jq '{status, filled_qty}'
# Expected: { "status": "PARTIAL", "filled_qty": "0.50000000" }

# Alice's remaining 1.5 BTC should still be in the ask book
curl -s http://localhost:8080/api/v1/orderbook/BTC-USD | jq .asks
# Expected: [{ "price": "50000.00", "quantity": "1.50000000" }]
```

---

### No match — price gap

Tests that orders with incompatible prices do not match.

```bash
# Alice sells at $55,000
curl -s -X POST http://localhost:8080/api/v1/orders \
  -d '{ "account_id": "alice-btc-uuid", "symbol": "BTC-USD",
        "side": "sell", "type": "limit",
        "price": "55000.00", "quantity": "1.00000000" }' \
  -H "Content-Type: application/json" | jq .status
# Expected: "OPEN"

# Bob bids only $50,000
curl -s -X POST http://localhost:8080/api/v1/orders \
  -d '{ "account_id": "bob-usd-uuid", "symbol": "BTC-USD",
        "side": "buy", "type": "limit",
        "price": "50000.00", "quantity": "1.00000000" }' \
  -H "Content-Type: application/json" | jq .status
# Expected: "OPEN"  (no match — price gap of $5,000)

# Both orders sit in the book
curl -s http://localhost:8080/api/v1/orderbook/BTC-USD | jq .
# Expected: bids: [$50k], asks: [$55k], no trades
```

---

### Cancel an open order

```bash
# Place an order
ORDER_ID=$(curl -s -X POST http://localhost:8080/api/v1/orders \
  -d '{ "account_id": "alice-btc-uuid", "symbol": "BTC-USD",
        "side": "sell", "type": "limit",
        "price": "60000.00", "quantity": "0.50000000" }' \
  -H "Content-Type: application/json" | jq -r .id)

# Cancel it
curl -s -X DELETE http://localhost:8080/api/v1/orders/$ORDER_ID | jq .status
# Expected: "CANCELLED"

# Confirm it's gone from the order book
curl -s http://localhost:8080/api/v1/orderbook/BTC-USD | jq .asks
# Should not contain the $60,000 ask
```

---

### Ledger balance invariant check

Verifies the double-entry property holds across all settled trades.

```bash
# After running several settlements, verify the invariant via direct SQL
docker exec -it clearing-engine-postgres-1 psql -U clearing -d clearing -c "
  SELECT
    SUM(CASE WHEN entry_type = 'CREDIT' THEN amount ELSE 0 END) AS total_credits,
    SUM(CASE WHEN entry_type = 'DEBIT'  THEN amount ELSE 0 END) AS total_debits,
    SUM(CASE WHEN entry_type = 'CREDIT' THEN amount ELSE 0 END) -
    SUM(CASE WHEN entry_type = 'DEBIT'  THEN amount ELSE 0 END) AS difference
  FROM ledger_entries
  WHERE asset = 'BTC';
"
```

Expected output — difference must always be zero:
```
 total_credits | total_debits | difference
---------------+--------------+------------
  3.00000000   | 3.00000000   |  0.00000000
```

---

## Running the Test Suite

### Unit tests

Tests the matching engine, netting logic, and ledger calculations in isolation — no database required.

```bash
make test-unit
# or
go test -race ./internal/...
```

Expected output:
```
ok  clearing-engine/internal/engine      0.012s
ok  clearing-engine/internal/settlement  0.008s
ok  clearing-engine/internal/store       0.003s
```

### Integration tests

Spins up a real PostgreSQL instance via testcontainers, runs the full order → match → settle flow, and tears it down automatically.

```bash
make test-integration
# or
go test -race ./tests/integration/...
```

Expected output:
```
=== RUN   TestFullTradeFlow
    ✓ accounts created
    ✓ sell order placed: status=OPEN
    ✓ buy order placed: status=FILLED
    ✓ trade created: status=PENDING
    ✓ settlement ran: 1 settled, 4 ledger entries
    ✓ alice BTC balance = 1.00000000
    ✓ alice USD balance = 50000.00000000
    ✓ bob   BTC balance = 1.00000000
    ✓ bob   USD balance = 50000.00000000
    ✓ ledger invariant holds: difference = 0
--- PASS: TestFullTradeFlow (1.24s)

=== RUN   TestPartialFill
--- PASS: TestPartialFill (0.98s)

=== RUN   TestNoMatchPriceGap
--- PASS: TestNoMatchPriceGap (0.87s)

=== RUN   TestSettlementAtomicity
--- PASS: TestSettlementAtomicity (1.10s)

=== RUN   TestConcurrentOrders
--- PASS: TestConcurrentOrders (1.45s)

PASS  coverage: 84.2% of statements
```

### Race detector

```bash
go test -race ./...
# Must produce zero DATA RACE warnings
```

### All tests

```bash
make test
```

---

## Verifying Kubernetes Deployment

```bash
# Check all pods are running
kubectl get pods -n clearing-engine
```

Expected:
```
NAME                               READY   STATUS    RESTARTS   AGE
clearing-engine-6d8f9b7c4-xk2pq   1/1     Running   0          2m
clearing-engine-6d8f9b7c4-m9rlt   1/1     Running   0          2m
postgres-0                         1/1     Running   0          3m
```

```bash
# Check liveness and readiness probes passed
kubectl describe pod -l app=clearing-engine -n clearing-engine | grep -A5 "Conditions:"
```

Expected:
```
Conditions:
  Type              Status
  Initialized       True
  Ready             True
  ContainersReady   True
```

```bash
# Hit the health endpoint through the K8s service
SERVICE_URL=$(minikube service clearing-engine -n clearing-engine --url)
curl -s $SERVICE_URL/health | jq .
# Expected: { "status": "ok", "db": "ok" }
```

---

## Project Structure

```
clearing-engine/
├── cmd/server/main.go           # Entry point
├── internal/
│   ├── api/                     # HTTP handlers + router (Gin)
│   ├── engine/                  # Order book + matching + netting
│   ├── settlement/              # Settlement service + ledger writes
│   ├── store/                   # DB access layer (pgx)
│   └── models/                  # Shared Go structs
├── migrations/                  # SQL migration files
├── tests/integration/           # End-to-end tests (testcontainers)
├── deploy/
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── k8s/                     # Kubernetes manifests
└── Makefile
```

---

## Built with AI-Assisted Development

This project was built using AI tooling to demonstrate how modern engineers ship faster without sacrificing quality.

| Tool | How it was used | Time saved |
|---|---|---|
| **IBM Bob** | Agentic mode scaffolded the full project structure, Makefile, and Dockerfile in a single session | ~4 hours |
| **Claude (Anthropic)** | Reviewed ledger schema — caught the need for `balance_before` / `balance_after` columns before coding began; generated test cases | ~3 hours |
| **GitHub Copilot** | Inline suggestions for repetitive pgx query patterns across the store layer | ~2 hours |

**Total build time: ~2.5 days** vs an estimated 1–2 weeks without AI tooling.

The design document (`DESIGN.md`) was also generated and iterated with Claude, then used as the direct reference during implementation — demonstrating prompt engineering and AI-assisted architecture review as a real workflow, not just autocomplete.

---

## Key Design Decisions

**Why double-entry bookkeeping?**
Every monetary movement creates two equal and opposite entries. This makes the ledger self-auditing — any discrepancy between debits and credits signals a bug. It's how every real bank and exchange operates.

**Why is settlement explicit (not automatic)?**
Real clearinghouses run settlement in batches (e.g. T+1 or T+2). The explicit `POST /settlement/run` endpoint mirrors this, letting you inspect the pending state before funds move.

**Why `NUMERIC(30,8)` instead of `FLOAT`?**
Floating point arithmetic is lossy — `0.1 + 0.2 != 0.3` in IEEE 754. Financial systems always use fixed-precision decimal types. `NUMERIC(30,8)` gives 8 decimal places of precision across numbers up to 10^22.

**Why append-only ledger entries?**
Ledger entries are never updated or deleted. The `balance_before` and `balance_after` columns on each entry mean you can reconstruct any account's full history from the ledger table alone, without relying on the `accounts.balance` column.

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `clearing` | Database name |
| `DB_USER` | `clearing` | Database user |
| `DB_PASSWORD` | — | Database password (required) |
| `DB_MAX_CONNS` | `10` | Connection pool size |
| `LOG_LEVEL` | `info` | Log level: debug / info / warn / error |

---

*Sathvik Allundi · 2025 · Built with IBM Bob, Claude, and GitHub Copilot*
