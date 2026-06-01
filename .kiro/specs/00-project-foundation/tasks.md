# Tasks — Project Foundation & Clean Architecture Setup

## Overview

Implementation tasks for spec `00-project-foundation`. Complete these tasks in order — each task builds on the previous one. All subsequent specs (01–05) depend on this foundation being in place.

---

- [ ] 1. Initialize Go module and directory skeleton
  - Run `go mod init github.com/cjunior1/billing` at the project root
  - Create all top-level directories: `cmd/ingress/`, `cmd/engine/`, `cmd/admin/`, `internal/`, `pkg/`, `db/migrations/`, `docs/`
  - Create all `internal/` subdirectories following the Clean Architecture layout: `domain/entity/`, `domain/valueobject/`, `domain/repository/`, `usecase/product/`, `usecase/tariff/`, `usecase/ingress/`, `usecase/engine/`, `usecase/dlq/`, `adapter/http/handler/`, `adapter/http/middleware/`, `adapter/http/response/`, `adapter/nats/publisher/`, `adapter/nats/subscriber/`, `adapter/repository/postgres/`, `adapter/repository/redis/`, `infrastructure/postgres/`, `infrastructure/redis/`, `infrastructure/nats/`, `infrastructure/httpserver/`
  - Create `pkg/` subdirectories: `pkg/config/`, `pkg/logger/`, `pkg/cel/`, `pkg/pagination/`
  - Add a `.gitkeep` file to each empty directory so they are tracked by git
  - Verify `go build ./...` succeeds on the empty module
  - _Requirements: REQ-01_

- [ ] 2. Add and pin all project dependencies in go.mod
  - Add all required dependencies with exact versions:
    - `github.com/google/uuid v1.6.0`
    - `github.com/shopspring/decimal v1.4.0`
    - `github.com/nats-io/nats.go v1.36.0`
    - `github.com/jackc/pgx/v5 v5.6.0`
    - `github.com/redis/go-redis/v9 v9.6.1`
    - `github.com/golang-migrate/migrate/v4 v4.17.1`
    - `google.golang.org/cel-go v0.20.1`
    - `github.com/stretchr/testify v1.9.0` (testing)
  - Run `go mod tidy` and commit the resulting `go.sum`
  - Verify no `latest` or open version ranges exist in `go.mod`
  - _Requirements: REQ-01_

- [ ] 3. Implement the `pkg/config` loader
  - Create `pkg/config/loader.go` with a generic `Load[T any](cfg *T) error` function
  - Use struct field tags `env:"VAR_NAME"`, `default:"value"`, and `required:"true"` to drive loading
  - Implement reflection-based env var reading: for each exported field, read the corresponding env var; apply default if env var is absent; return a descriptive error listing all missing required vars
  - Support field types: `string`, `int`, `bool`, `time.Duration`
  - Write unit tests in `pkg/config/loader_test.go` covering: all required vars present, missing required var returns error with var name, default applied when env var absent, invalid int value returns parse error
  - _Requirements: REQ-03_

- [ ] 4. Implement the `pkg/logger` package
  - Create `pkg/logger/logger.go` with `func New(serviceName, level string) *slog.Logger` that returns a JSON-format `slog.Logger` with `service` attribute pre-set
  - Implement `func FromContext(ctx context.Context) *slog.Logger` that retrieves a logger stored in context, falling back to `slog.Default()`
  - Implement `func WithTraceID(ctx context.Context, traceID string) context.Context` that stores a logger enriched with `trace_id` into the context
  - Implement `func WithLogger(ctx context.Context, log *slog.Logger) context.Context` for storing a logger in context
  - Ensure `LOG_LEVEL` env var values `debug`, `info`, `warn`, `error` are all handled; default to `info` for unknown values
  - Write unit tests verifying: JSON output format, `service` field present, `trace_id` propagated via context, unknown log level defaults to info
  - _Requirements: REQ-04_

- [ ] 5. Define all domain entities in `internal/domain/entity/`
  - Create `product.go` with `ProductStatus` type, `active`/`inactive` constants, and `Product` struct (fields: `ID uuid.UUID`, `Name string`, `Description string`, `ExternalCode string`, `Status ProductStatus`, `CreatedAt time.Time`, `UpdatedAt time.Time`)
  - Create `tariff.go` with `TariffStatus` type, `active`/`inactive` constants, `Tariff` struct (fields: `ID`, `ProductID`, `Formula string`, `Description string`, `ValidFrom time.Time`, `ValidTo *time.Time`, `Status TariffStatus`, `Tiers []VolumeTier`, `CreatedAt`, `UpdatedAt`), and `VolumeTier` struct (fields: `ID`, `TariffID`, `MinQty decimal.Decimal`, `MaxQty *decimal.Decimal`, `UnitPrice decimal.Decimal`, `CreatedAt`)
  - Create `lookup.go` with `LookupTable` struct (fields: `ID`, `Name string`, `Description string`, `CreatedAt`, `UpdatedAt`) and `LookupEntry` struct (fields: `ID`, `LookupTableID`, `Key string`, `Value string`, `CreatedAt`)
  - Create `event.go` with `EventSource` type (`api`/`batch` constants), `DLQErrorCode` type with constants `ErrCodeNoTariff`, `ErrCodeUnresolvedVar`, `ErrCodeFormulaError`, `ErrCodeFormulaTimeout`, `ErrCodeInternal`, `UsageEvent` struct, `BilledEvent` struct, and `DLQEvent` struct — all fields as specified in the design
  - Verify the `entity` package imports only `time`, `github.com/google/uuid`, and `github.com/shopspring/decimal` — no other imports
  - _Requirements: REQ-06_

- [ ] 6. Define value objects in `internal/domain/valueobject/`
  - Create `money.go` with unexported `Money` struct holding `amount decimal.Decimal` and `currency string`
  - Implement `func NewMoney(amount decimal.Decimal, currency string) (Money, error)` that returns `ErrNegativeAmount` if `amount.IsNegative()` and `ErrMissingCurrency` if `currency == ""`
  - Implement read-only accessor methods: `Amount() decimal.Decimal`, `Currency() string`
  - Implement `Add(other Money) (Money, error)` that returns an error if currencies differ
  - Implement `String() string` returning `"<amount> <currency>"` (e.g., `"1.50 BRL"`)
  - Write unit tests covering: valid construction, negative amount rejected, empty currency rejected, Add with matching currencies, Add with mismatched currencies returns error
  - _Requirements: REQ-06_

- [ ] 7. Define all domain errors in `internal/domain/errors.go`
  - Define sentinel errors using `errors.New(...)` for all error cases listed in the design: `ErrProductNotFound`, `ErrTariffNotFound`, `ErrUsageEventNotFound`, `ErrInvalidFormula`, `ErrOverlappingTariff`, `ErrInvalidTierRange`, `ErrNegativeAmount`, `ErrMissingCurrency`, `ErrNoActiveTariff`, `ErrUnresolvedVariable`, `ErrFormulaEvaluation`, `ErrDuplicateEvent`, `ErrCacheMiss`
  - Verify all errors are in the `domain` package (not a sub-package) so they can be imported by any layer
  - Write a unit test that verifies `errors.Is` works correctly for each sentinel error when wrapped with `fmt.Errorf("context: %w", err)`
  - _Requirements: REQ-05, REQ-06_

- [ ] 8. Define all repository interfaces in `internal/domain/repository/`
  - Create `product_repository.go` with `ProductRepository` interface and `ProductFilter` struct (fields: `Status *entity.ProductStatus`, `Page int`, `PageSize int`)
  - Create `tariff_repository.go` with `TariffRepository` interface: `Create`, `Update`, `FindByID`, `FindActiveByProductCode(ctx, productCode string) (*entity.Tariff, error)`, `ListByProduct`
  - Create `volume_tier_repository.go` with `VolumeTierRepository` interface: `CreateBatch`, `FindByTariffID`, `DeleteByTariffID`
  - Create `lookup_repository.go` with `LookupTableRepository` and `LookupEntryRepository` interfaces
  - Create `event_repository.go` with `UsageEventRepository`, `BilledEventRepository`, and `DLQEventRepository` interfaces — include `MarkReplayed(ctx, id uuid.UUID) error` on DLQ repo
  - Create `cache_repository.go` with `CacheRepository` interface: `Get`, `Set`, `Delete`, `HGetAll`, `HSet`, `Incr`, `SetNX` — all with `context.Context` as first parameter
  - Verify the `repository` package imports only `context`, `time`, `github.com/google/uuid`, and `internal/domain/entity` — no infrastructure imports
  - _Requirements: REQ-02, REQ-06_

- [ ] 9. Implement the `pkg/pagination` package
  - Create `pkg/pagination/pagination.go` with `Page` struct (fields: `Page int`, `PageSize int`) and `Result[T any]` struct (fields: `Items []T`, `Total int`, `Page int`, `PageSize int`)
  - Implement `func (p Page) Offset() int` returning `(p.Page - 1) * p.PageSize`
  - Implement `func (p Page) Limit() int` returning `p.PageSize`
  - Implement `func NewPage(page, pageSize int) Page` with defaults: page defaults to 1 if <= 0, pageSize defaults to 20 if <= 0, pageSize capped at 100
  - Write unit tests for offset calculation, limit, and default/cap behavior
  - _Requirements: REQ-01_

- [ ] 10. Implement infrastructure clients in `internal/infrastructure/`
  - Create `internal/infrastructure/postgres/postgres.go` with `func NewPool(ctx context.Context, databaseURL string, opts PoolOptions) (*pgxpool.Pool, error)` — `PoolOptions` holds `MaxConns`, `MinConns`, `MaxConnLifetime`, `MaxConnIdleTime` with sensible defaults; verify connectivity with `pool.Ping(ctx)` before returning
  - Create `internal/infrastructure/redis/redis.go` with `func NewClient(addr, password string, db int) (*redis.Client, error)` — verify connectivity with `client.Ping(ctx)` before returning
  - Create `internal/infrastructure/nats/nats.go` with `func NewConnection(url string) (*nats.Conn, error)` and `func NewJetStream(conn *nats.Conn) (nats.JetStreamContext, error)` — ensure the `EVENTS` stream exists (create if absent) with subjects `events.raw`, `events.billed`, `events.dlq`
  - Create `internal/infrastructure/httpserver/server.go` with `Server` struct wrapping `http.Server`; implement `func New(port int, handler http.Handler, log *slog.Logger) *Server` and `func (s *Server) ListenAndServeWithGracefulShutdown()` that listens for `SIGINT`/`SIGTERM` and calls `server.Shutdown(ctx)` with a 30-second timeout
  - _Requirements: REQ-01, REQ-02_

- [ ] 11. Implement HTTP middleware in `internal/adapter/http/middleware/`
  - Create `request_id.go` with middleware that generates a UUID request ID, sets it in the `X-Request-ID` response header, and stores it in context
  - Create `logging.go` with middleware that logs each request on completion with fields: `method`, `path`, `status`, `duration_ms`, `request_id`; use `logger.FromContext(ctx)` to get the logger
  - Create `recovery.go` with middleware that defers a `recover()` call, logs the panic with stack trace using `debug.Stack()`, and returns HTTP 500
  - Create `cors.go` with basic CORS middleware allowing configurable origins (defaults to `*` for MVP)
  - Write unit tests for each middleware using `httptest.NewRecorder()` and `httptest.NewRequest()`
  - _Requirements: REQ-04, REQ-05_

- [ ] 12. Implement HTTP response helpers in `internal/adapter/http/response/`
  - Create `envelope.go` with `Response[T any]` struct: `Data T`, `Error *APIError`; and `APIError` struct: `Code string`, `Message string`, `Details []FieldError`; and `FieldError` struct: `Field string`, `Message string`
  - Implement `func JSON(w http.ResponseWriter, status int, data any)` that writes the JSON envelope with correct `Content-Type` header
  - Implement `func Success(w http.ResponseWriter, status int, data any)` wrapping data in `Response{Data: data}`
  - Implement `func Error(w http.ResponseWriter, status int, code, message string)` wrapping error in `Response{Error: &APIError{...}}`
  - Implement `func ValidationError(w http.ResponseWriter, errors []FieldError)` returning HTTP 422
  - Implement `func HTTPStatusFromError(err error) int` mapping all domain sentinel errors to HTTP status codes as specified in the design
  - Write unit tests verifying JSON output shape for success, error, and validation error responses
  - _Requirements: REQ-05_

- [ ] 13. Create minimal `main.go` bootstrap for each service
  - Create `cmd/ingress/main.go` with the bootstrap pattern from the design: load config → setup logger → connect NATS + Redis → wire empty use cases (stubs) → register routes → start server; define `IngressConfig` struct with fields: `HTTPPort int`, `ServiceName string`, `NATSUrl string`, `NATSStream string`, `RedisAddr string`, `RedisPass string`, `LogLevel string`
  - Create `cmd/engine/main.go` with the same pattern; define `EngineConfig` struct with all fields from the design including `WorkerPoolSize int`, `DatabaseURL string`, `CacheTTLSecs int`
  - Create `cmd/admin/main.go` with the same pattern; define `AdminConfig` struct with `HTTPPort`, `ServiceName`, `DatabaseURL`, `RedisAddr`, `RedisPass`, `LogLevel`
  - Each `main.go` must call `config.Load`, `logger.New`, connect infrastructure, and start the HTTP server — no business logic
  - Implement `exitOnError(log *slog.Logger, op string, err error)` helper in each main package
  - Verify `go build ./cmd/...` succeeds
  - _Requirements: REQ-01, REQ-02, REQ-03_

- [ ] 14. Create `docker-compose.yml` with all infrastructure services
  - Define `postgres` service: image `postgres:16-alpine`, env vars `POSTGRES_DB=billing`, `POSTGRES_USER=billing`, `POSTGRES_PASSWORD=billing`, port `5432:5432`, healthcheck `pg_isready -U billing` with interval 5s, timeout 5s, retries 5
  - Define `redis` service: image `redis:7-alpine`, port `6379:6379`, healthcheck `redis-cli ping` with interval 5s, timeout 3s, retries 5
  - Define `nats` service: image `nats:2.10-alpine`, command `["-js", "-m", "8222"]`, ports `4222:4222` (client) and `8222:8222` (monitoring), healthcheck `wget -qO- http://localhost:8222/healthz` with interval 5s, timeout 3s, retries 5
  - Add a `networks` section with a single `billing` bridge network shared by all services
  - Verify `docker compose up -d` starts all three services and all health checks pass within 30 seconds
  - _Requirements: REQ-07_

- [ ] 15. Create the `Makefile` with all required targets
  - Implement `make up`: runs `docker compose up -d`
  - Implement `make down`: runs `docker compose down`
  - Implement `make build`: runs `go build ./cmd/...`
  - Implement `make test`: runs `go test ./... -race -count=1`
  - Implement `make lint`: runs `golangci-lint run ./...`
  - Implement `make migrate`: runs `golang-migrate` up against `$$DATABASE_URL`
  - Implement `make migrate-down`: runs `golang-migrate` down 1
  - Implement `make tidy`: runs `go mod tidy`
  - Add `.PHONY` declaration for all targets
  - Add a `make help` target that prints all available targets with descriptions
  - Verify each target executes without error in a clean environment
  - _Requirements: REQ-07_

- [ ] 16. Create `.golangci.yml` linter configuration
  - Enable linters: `errcheck`, `govet`, `staticcheck`, `revive`, `goimports`, `exhaustive`, `noctx`, `bodyclose`, `gosec`
  - Configure `revive` rules: `exported`, `error-return`, `error-naming`
  - Add `exclude-rules` to skip `errcheck` in `_test.go` files
  - Configure `depguard` to forbid imports of `database/sql`, `net/http` (raw), and any infrastructure package from within `internal/domain/`
  - Verify `make lint` passes on the current codebase with zero errors
  - _Requirements: REQ-01, REQ-02_

- [ ] 17. Write integration smoke test for local infrastructure
  - Create `internal/infrastructure/integration_test.go` with build tag `//go:build integration`
  - Write `TestPostgresConnectivity` that connects to PostgreSQL using `DATABASE_URL` env var and runs `SELECT 1`
  - Write `TestRedisConnectivity` that connects to Redis using `REDIS_ADDR` env var and runs `PING`
  - Write `TestNATSConnectivity` that connects to NATS using `NATS_URL` env var, creates a JetStream context, and verifies the `EVENTS` stream exists
  - Add `make test-integration` target to `Makefile` that runs `go test -tags integration ./internal/infrastructure/... -v`
  - Document in `README.md` that `make up` must be run before `make test-integration`
  - _Requirements: REQ-07_
