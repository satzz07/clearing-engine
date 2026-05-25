# Changes Log

This file tracks repository-level changes over time.

## How to use
- Add a new dated entry at the top for every meaningful repository change.
- Keep entries concise and technical.
- Include:
  - summary
  - affected files/modules
  - reason for change
  - verification performed
- Prefer updating this file in the same commit as the code change.

---

## 2026-05-25

### Summary
- Updated Go module/import path from `github.com/sathvikallundi/clearing-engine` to `github.com/satzz07/clearing-engine`
- Fixed repository compile/test issues introduced or exposed during the module path migration
- Refactored API handlers to use interfaces instead of concrete dependencies for testability
- Brought handler tests and mocks into a passing state
- Verified the full repository with `go test ./...`

### Affected areas
- `go.mod`
- `cmd/server/main.go`
- `internal/api/router.go`
- `internal/api/handler/*`
- `internal/engine/*`
- `internal/models/*`
- `internal/settlement/*`
- `internal/store/*`

### Detailed changes

#### 1. Module path migration
Changed module/import path:
- from: `github.com/sathvikallundi/clearing-engine`
- to: `github.com/satzz07/clearing-engine`

Updated all internal imports accordingly across the repository.

#### 2. Store transaction and pgx fixes
Fixed pgx-related compile issues:
- changed `BeginTx` in `internal/store/postgres.go` to return `pgx.Tx`
- replaced invalid `pgx.CommandTag` usage with `pgx/v5/pgconn.CommandTag` in:
  - `internal/store/account_store.go`
  - `internal/store/order_store.go`
  - `internal/store/trade_store.go`

#### 3. Order handler decimal initialization fix
In `internal/api/handler/order_handler.go`:
- replaced invalid `req.Price.Zero()` usage
- initialized `FilledQty` with a valid zero decimal expression

#### 4. Model test fixes
In `internal/models/models_test.go`:
- restored missing imports for `models` and `decimal`
- changed decimal assertion to use numeric equality instead of struct equality

#### 5. Handler dependency refactor
Added:
- `internal/api/handler/interfaces.go`

Refactored handlers to depend on interfaces instead of concrete store/service implementations:
- `internal/api/handler/account_handler.go`
- `internal/api/handler/order_handler.go`
- `internal/api/handler/settlement_handler.go`
- `internal/api/handler/system_handler.go`

Reason:
- existing tests used mocks
- constructors previously required concrete types
- interface-based dependencies made handlers testable without real store/service instances

#### 6. Handler test and mock cleanup
Updated test mocks to satisfy the new interfaces and removed duplicate declarations:
- `internal/api/handler/account_handler_test.go`
- `internal/api/handler/order_handler_test.go`
- `internal/api/handler/settlement_handler_test.go`
- `internal/api/handler/system_handler_test.go`

Fixes included:
- adding missing mock methods
- consolidating `MockTradeStore`
- removing duplicate type/method declarations
- updating mock DB stats return type for interface compatibility

### Verification
Commands run:
```bash
go test ./internal/api/handler
go test ./...
```

Result:
- all tests passing

### Notes
This file should be updated whenever:
- module paths change
- public interfaces change
- data model/store behavior changes
- tests are significantly refactored
- infra/setup scripts are added or changed
