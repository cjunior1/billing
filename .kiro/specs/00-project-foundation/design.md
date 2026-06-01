# Design — Project Foundation & Clean Architecture Setup

## Overview

This document describes the technical design for the project foundation: Go module layout, Clean Architecture package structure, configuration, logging, error handling, shared domain entities, and local development tooling.

All subsequent specs (01–05) build on top of this foundation. Decisions made here are binding for the entire codebase.

---

## 1. Architecture: Clean Architecture Layers

The project enforces a strict dependency rule: **dependencies point inward only**. Outer layers know about inner layers; inner layers know nothing about outer layers.

```mermaid
graph TD
    subgraph Infrastructure["Layer 4 — Infrastructure"]
        HTTP["HTTP Server"]
        PG["PostgreSQL Driver (pgx)"]
        RD["Redis Client"]
        NT["NATS JetStream Client"]
    end

    subgraph Adapters["Layer 3 — Adapters"]
        HH["HTTP Handlers"]
        NP["NATS Publishers"]
        NS["NATS Subscribers"]
        PR["Postgres Repositories"]
        RR["Redis Repositories"]
    end

    subgraph UseCases["Layer 2 — Use Cases"]
        UC1["IngestEvent"]
        UC2["PriceEvent"]
        UC3["CreateProduct"]
        UC4["ReplayDLQEvent"]
    end

    subgraph Domain["Layer 1 — Domain"]
        EN["Entities"]
        VO["Value Objects"]
        RI["Repository Interfaces"]
        DE["Domain Errors"]
    end

    Infrastructure --> Adapters
    Adapters --> UseCases
    UseCases --> Domain

    style Domain fill:#e8eaf6,stroke:#3949ab
    style UseCases fill:#e8f5e9,stroke:#2e7d32
    style Adapters fill:#fff3e0,stroke:#e65100
    style Infrastructure fill:#fce4ec,stroke:#c62828
```

**Dependency rule:** `infrastructure → adapter → usecase → domain`

The `domain` package imports **nothing** from this project or any external library (only Go stdlib).

---

## 2. Project Layout

```
github.com/cjunior1/billing/
│
├── cmd/
│   ├── ingress/
│   │   └── main.go          ← Ingress Service entry point
│   ├── engine/
│   │   └── main.go          ← Pricing Engine entry point
│   └── admin/
│       └── main.go          ← Admin API entry point
│
├── internal/
│   ├── domain/              ← Layer 1: pure business types
│   │   ├── entity/          ← Structs: Product, Tariff, UsageEvent, etc.
│   │   ├── valueobject/     ← Money, EventStatus, TariffStatus
│   │   ├── repository/      ← Repository interfaces (Go interfaces only)
│   │   └── errors.go        ← Sentinel & typed domain errors
│   │
│   ├── usecase/             ← Layer 2: use case interactors
│   │   ├── product/         ← CreateProduct, UpdateProduct, etc.
│   │   ├── tariff/          ← CreateTariff, ValidateFormula, etc.
│   │   ├── ingress/         ← IngestEvent, ProcessBatch
│   │   ├── engine/          ← PriceEvent, ResolveEligibility
│   │   └── dlq/             ← ReplayDLQEvent
│   │
│   ├── adapter/             ← Layer 3: interface adapters
│   │   ├── http/
│   │   │   ├── handler/     ← HTTP request handlers (one file per resource)
│   │   │   ├── middleware/  ← Auth, logging, recovery, request ID
│   │   │   └── response/    ← JSON envelope helpers
│   │   ├── nats/
│   │   │   ├── publisher/   ← NATS message publishers
│   │   │   └── subscriber/  ← NATS consumer setup
│   │   └── repository/
│   │       ├── postgres/    ← pgx-based repo implementations
│   │       └── redis/       ← Redis cache implementations
│   │
│   └── infrastructure/      ← Layer 4: framework & driver wiring
│       ├── postgres/        ← Connection pool setup
│       ├── redis/           ← Redis client setup
│       ├── nats/            ← NATS JetStream client setup
│       └── httpserver/      ← HTTP server lifecycle (start/shutdown)
│
├── pkg/
│   ├── cel/                 ← CEL environment, compiler, evaluator
│   ├── config/              ← Typed config loader (env vars)
│   ├── logger/              ← slog setup and context helpers
│   └── pagination/          ← Shared pagination types
│
├── db/
│   └── migrations/          ← golang-migrate SQL files
│
├── docs/                    ← PRD, ADRs, planning artifacts
├── docker-compose.yml
├── Makefile
├── .golangci.yml
└── go.mod
```

---

## 3. Domain Entity Diagram

Relationships between all core domain entities.

```mermaid
erDiagram
    Product {
        uuid id PK
        string name
        string description
        string external_code
        string status
        timestamp created_at
        timestamp updated_at
    }

    Tariff {
        uuid id PK
        uuid product_id FK
        string formula
        string description
        string status
        timestamp valid_from
        timestamp valid_to
        timestamp created_at
        timestamp updated_at
    }

    VolumeTier {
        uuid id PK
        uuid tariff_id FK
        decimal min_qty
        decimal max_qty
        decimal unit_price
        timestamp created_at
    }

    LookupTable {
        uuid id PK
        string name
        string description
        timestamp created_at
        timestamp updated_at
    }

    LookupEntry {
        uuid id PK
        uuid lookup_table_id FK
        string key
        string value
        timestamp created_at
    }

    UsageEvent {
        uuid id PK
        string product_code
        string merchant_id
        decimal amount
        jsonb metadata
        string source
        uuid batch_id
        timestamp occurred_at
        timestamp ingested_at
    }

    BilledEvent {
        uuid id PK
        uuid usage_event_id FK
        uuid tariff_id FK
        string formula_used
        jsonb input_vars
        decimal result_amount
        timestamp billed_at
    }

    DLQEvent {
        uuid id PK
        uuid usage_event_id FK
        jsonb original_event
        string error_code
        string error_message
        int retry_count
        timestamp failed_at
        timestamp replayed_at
    }

    Product ||--o{ Tariff : "has many"
    Tariff ||--o{ VolumeTier : "has many"
    LookupTable ||--o{ LookupEntry : "has many"
    UsageEvent ||--o| BilledEvent : "produces"
    UsageEvent ||--o| DLQEvent : "may fail to"
    Tariff ||--o{ BilledEvent : "applied in"
```

---

## 4. System Context & Service Interactions

High-level view of the three services and how they interact with infrastructure.

```mermaid
graph LR
    ExtAPI["External System\n(REST client)"]
    AdminUser["Admin User\n(Browser)"]
    ExtBilling["External Billing\n/ Reporting"]

    subgraph Platform["Billing Platform"]
        Ingress["Ingress Service\ncmd/ingress"]
        Engine["Pricing Engine\ncmd/engine"]
        Admin["Admin API\ncmd/admin"]
    end

    subgraph Infra["Infrastructure"]
        NATS[("NATS JetStream")]
        PG[("PostgreSQL")]
        Redis[("Redis")]
    end

    ExtAPI -->|"POST /events"| Ingress
    AdminUser -->|"CRUD / UI"| Admin
    Ingress -->|"publish events.raw"| NATS
    NATS -->|"consume events.raw"| Engine
    Engine -->|"publish events.billed"| NATS
    Engine -->|"publish events.dlq"| NATS
    NATS -->|"consume events.billed"| ExtBilling
    Admin -->|"read/write"| PG
    Admin -->|"cache invalidation"| Redis
    Engine -->|"read rules/lookups"| Redis
    Engine -.->|"fallback read"| PG
    PG -.->|"sync on write"| Redis

    style Platform fill:#f5f5f5,stroke:#9e9e9e
    style Infra fill:#e3f2fd,stroke:#1565c0
```

---

## 5. Event Processing Flow (Pricing Engine)

Detailed step-by-step flow of a single event through the Pricing Engine.

```mermaid
flowchart TD
    A(["NATS: events.raw\n(message received)"]) --> B["Check idempotency\nRedis: processed:{event_id}"]

    B -->|"key exists"| C["Ack message\nSkip — already processed"]
    B -->|"key absent"| D["Resolve active tariff\nRedis: tariff:{product_code}:active"]

    D -->|"cache miss"| E["Fallback: query PostgreSQL\n(200ms timeout)"]
    E -->|"not found"| F["Route to DLQ\nerror: NO_TARIFF_FOUND"]
    E -->|"found"| G["Build variable context"]
    D -->|"cache hit"| G

    G --> H["Resolve volume tier\nRedis: usage_count:{merchant}:{product}:{period}"]
    G --> I["Resolve lookup values\nRedis: lookup:{table_name}"]

    H --> J["Execute CEL formula\n(100ms timeout)"]
    I --> J

    J -->|"timeout"| K["Route to DLQ\nerror: FORMULA_TIMEOUT"]
    J -->|"eval error"| L["Route to DLQ\nerror: FORMULA_ERROR"]
    J -->|"success"| M["Publish to NATS: events.billed"]

    M --> N["Persist BilledEvent\nPostgreSQL (async)"]
    M --> O["Set idempotency key\nRedis: processed:{event_id} TTL 72h"]
    M --> P["Ack NATS message"]

    F --> Q(["DLQ: events.dlq"])
    K --> Q
    L --> Q
    Q --> R["Persist DLQEvent\nPostgreSQL"]

    style A fill:#e8f5e9,stroke:#2e7d32
    style Q fill:#ffebee,stroke:#c62828
    style C fill:#f5f5f5,stroke:#9e9e9e
```

---

## 6. Ingress Service Flow

Flow for both the real-time API path and the batch upload path.

```mermaid
flowchart TD
    subgraph RealTime["Real-Time Path"]
        RT1(["POST /api/v1/events"]) --> RT2["Validate JSON schema"]
        RT2 -->|"invalid"| RT3["Return 422\nfield errors"]
        RT2 -->|"valid"| RT4["Check Idempotency-Key header\nRedis: idempotency:{key}"]
        RT4 -->|"key exists"| RT5["Return 202\noriginal event_id"]
        RT4 -->|"key absent"| RT6["Assign UUID event_id"]
        RT6 --> RT7["Publish to NATS: events.raw"]
        RT7 --> RT8["Store idempotency key\nRedis TTL 24h"]
        RT8 --> RT9["Return 202 Accepted\n{ event_id }"]
    end

    subgraph Batch["Batch Path"]
        B1(["POST /api/v1/events/batch\n(multipart file)"]) --> B2["Validate file format\nCSV or JSONLines"]
        B2 -->|"invalid"| B3["Return 400"]
        B2 -->|"valid"| B4["Assign batch_id\nReturn 202 Accepted"]
        B4 --> B5["Parse file rows\nasync worker"]
        B5 --> B6{"Row valid?"}
        B6 -->|"no"| B7["Collect row error\nfor batch status"]
        B6 -->|"yes"| B8["Publish individual event\nNATS: events.raw\n(rate limited: 1000/s)"]
        B8 --> B9["Increment batch counters\nRedis: batch:{batch_id}:status"]
        B7 --> B9
        B9 --> B10{"All rows\nprocessed?"}
        B10 -->|"no"| B5
        B10 -->|"yes"| B11["Set batch status: completed\nRedis TTL 48h"]
    end

    style RealTime fill:#e8f5e9,stroke:#2e7d32
    style Batch fill:#e3f2fd,stroke:#1565c0
```

---

## 7. Cache Synchronization Flow

How PostgreSQL changes propagate to Redis after admin operations.

```mermaid
sequenceDiagram
    participant AdminUI as Admin UI
    participant AdminAPI as Admin API
    participant PG as PostgreSQL
    participant Redis as Redis Cache
    participant Engine as Pricing Engine

    AdminUI->>AdminAPI: PUT /api/v1/tariffs/{id}
    AdminAPI->>PG: UPDATE tariffs SET formula = ...
    PG-->>AdminAPI: OK

    AdminAPI->>PG: SELECT tariff + tiers WHERE product_code = X
    PG-->>AdminAPI: Tariff + VolumeTiers

    AdminAPI->>Redis: SET tariff:{product_code}:active (TTL 5min)
    Redis-->>AdminAPI: OK

    AdminAPI-->>AdminUI: 200 OK

    Note over Engine,Redis: Next event for product X
    Engine->>Redis: GET tariff:{product_code}:active
    Redis-->>Engine: Updated tariff (cache hit)
    Engine->>Engine: Execute formula with new rule
```

---

## 8. Error Propagation Flow

How errors travel across layers and are translated at each boundary.

```mermaid
flowchart LR
    PGErr["pgx error\n(e.g. no rows)"]
    RepoErr["domain.ErrProductNotFound\nwrapped with context"]
    UCErr["use case receives\ndomain error"]
    HTTPErr["HTTP 404\n{ error: { code: PRODUCT_NOT_FOUND } }"]

    PGErr -->|"postgres repo wraps"| RepoErr
    RepoErr -->|"propagated as-is"| UCErr
    UCErr -->|"handler maps via\nHTTPStatusFromError()"| HTTPErr

    NATSErr["NATS publish error"]
    EngineErr["engine wraps error\nroutes to DLQ"]
    DLQMsg["events.dlq message\n{ error_code, original_event }"]

    NATSErr -->|"engine catches"| EngineErr
    EngineErr -->|"publishes"| DLQMsg

    style PGErr fill:#ffebee,stroke:#c62828
    style NATSErr fill:#ffebee,stroke:#c62828
    style HTTPErr fill:#fff3e0,stroke:#e65100
    style DLQMsg fill:#fff3e0,stroke:#e65100
```

---

## 9. Service Bootstrap Pattern

Each `cmd/*/main.go` follows the same structure: load config → connect infrastructure → wire dependencies → start server.

```mermaid
flowchart TD
    S(["main()"])
    S --> C1["Load Config\nfrom env vars"]
    C1 -->|"missing required var"| E1["slog.Error + os.Exit(1)"]
    C1 -->|"ok"| C2["Setup slog logger\nJSON handler"]
    C2 --> C3["Connect Infrastructure\nNATS / Redis / PostgreSQL"]
    C3 -->|"connection error"| E1
    C3 -->|"ok"| C4["Wire Repositories\n(postgres, redis)"]
    C4 --> C5["Wire Use Cases\n(inject repo interfaces)"]
    C5 --> C6["Wire HTTP Handlers\n(inject use cases)"]
    C6 --> C7["Register routes\nhttp.ServeMux"]
    C7 --> C8["Start HTTP Server\nwith graceful shutdown"]
    C8 --> C9(["Listening...\nSIGINT/SIGTERM → drain → exit"])

    style S fill:#e8f5e9,stroke:#2e7d32
    style E1 fill:#ffebee,stroke:#c62828
    style C9 fill:#e8eaf6,stroke:#3949ab
```

**Code pattern:**

```go
// cmd/ingress/main.go
func main() {
    // 1. Load config
    cfg := &Config{}
    if err := config.Load(cfg); err != nil {
        slog.Error("invalid configuration", "err", err)
        os.Exit(1)
    }

    // 2. Setup logger
    log := logger.New(cfg.ServiceName, cfg.LogLevel)
    slog.SetDefault(log)

    // 3. Connect infrastructure
    natsConn, err := infrastructure.NewNATSClient(cfg.NATSUrl)
    exitOnError(log, "nats connect", err)

    redisClient, err := infrastructure.NewRedisClient(cfg.RedisAddr, cfg.RedisPass)
    exitOnError(log, "redis connect", err)

    // 4. Wire adapters and use cases (dependency injection)
    cacheRepo := redis.NewCacheRepository(redisClient)
    eventPub  := natsPublisher.NewEventPublisher(natsConn, cfg.NATSStream)
    ingestUC  := ingress.NewIngestEventUseCase(eventPub, cacheRepo)
    batchUC   := ingress.NewProcessBatchUseCase(eventPub, cacheRepo)

    // 5. Register HTTP handlers
    router := http.NewServeMux()
    handler.RegisterEventRoutes(router, ingestUC, batchUC, log)

    // 6. Start server with graceful shutdown
    srv := infrastructure.NewHTTPServer(cfg.HTTPPort, router, log)
    srv.ListenAndServeWithGracefulShutdown()
}
```

---

## 10. Domain Layer Design

### Entities (`internal/domain/entity/`)

All entities are plain Go structs. No methods that depend on external packages.

```go
// product.go
type ProductStatus string

const (
    ProductStatusActive   ProductStatus = "active"
    ProductStatusInactive ProductStatus = "inactive"
)

type Product struct {
    ID           uuid.UUID
    Name         string
    Description  string
    ExternalCode string
    Status       ProductStatus
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

```go
// tariff.go
type Tariff struct {
    ID          uuid.UUID
    ProductID   uuid.UUID
    Formula     string           // CEL expression
    Description string
    ValidFrom   time.Time
    ValidTo     *time.Time       // nil = open-ended
    Status      TariffStatus
    Tiers       []VolumeTier     // loaded eagerly when needed
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type VolumeTier struct {
    ID        uuid.UUID
    TariffID  uuid.UUID
    MinQty    decimal.Decimal
    MaxQty    *decimal.Decimal   // nil = unbounded
    UnitPrice decimal.Decimal
}
```

```go
// event.go
type UsageEvent struct {
    ID          uuid.UUID
    ProductCode string
    MerchantID  string
    Amount      decimal.Decimal
    Metadata    map[string]any
    OccurredAt  time.Time
    IngestedAt  time.Time
    Source      EventSource      // "api" | "batch"
    BatchID     *uuid.UUID
}

type BilledEvent struct {
    ID           uuid.UUID
    UsageEventID uuid.UUID
    TariffID     uuid.UUID
    FormulaUsed  string
    InputVars    map[string]any
    ResultAmount decimal.Decimal
    TierApplied  *VolumeTier
    BilledAt     time.Time
}

type DLQEvent struct {
    ID            uuid.UUID
    UsageEventID  *uuid.UUID
    OriginalEvent UsageEvent
    ErrorCode     DLQErrorCode
    ErrorMessage  string
    RetryCount    int
    FailedAt      time.Time
    ReplayedAt    *time.Time
}
```

### Value Objects (`internal/domain/valueobject/`)

```go
// money.go — wraps decimal to prevent float arithmetic errors
type Money struct {
    amount   decimal.Decimal
    currency string
}

func NewMoney(amount decimal.Decimal, currency string) (Money, error) {
    if amount.IsNegative() {
        return Money{}, ErrNegativeAmount
    }
    if currency == "" {
        return Money{}, ErrMissingCurrency
    }
    return Money{amount: amount, currency: currency}, nil
}

func (m Money) Amount() decimal.Decimal { return m.amount }
func (m Money) Currency() string        { return m.currency }
```

### Repository Interfaces (`internal/domain/repository/`)

```go
// product_repository.go
type ProductRepository interface {
    Create(ctx context.Context, p *entity.Product) error
    Update(ctx context.Context, p *entity.Product) error
    FindByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
    FindByExternalCode(ctx context.Context, code string) (*entity.Product, error)
    List(ctx context.Context, filter ProductFilter) ([]entity.Product, int, error)
    Deactivate(ctx context.Context, id uuid.UUID) error
}
```

```go
// cache_repository.go
type CacheRepository interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value any, ttl time.Duration) error
    Delete(ctx context.Context, keys ...string) error
    HGetAll(ctx context.Context, key string) (map[string]string, error)
    HSet(ctx context.Context, key string, values map[string]string) error
    Incr(ctx context.Context, key string) (int64, error)
    SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error)
}
```

### Domain Errors (`internal/domain/errors.go`)

```go
var (
    ErrProductNotFound    = errors.New("product not found")
    ErrTariffNotFound     = errors.New("tariff not found")
    ErrUsageEventNotFound = errors.New("usage event not found")

    ErrInvalidFormula     = errors.New("invalid CEL formula")
    ErrOverlappingTariff  = errors.New("tariff validity period overlaps with existing tariff")
    ErrInvalidTierRange   = errors.New("volume tier range is invalid or overlaps")
    ErrNegativeAmount     = errors.New("amount must be non-negative")
    ErrMissingCurrency    = errors.New("currency is required")

    ErrNoActiveTariff     = errors.New("no active tariff found for product")
    ErrUnresolvedVariable = errors.New("formula references an unresolved variable")
    ErrFormulaEvaluation  = errors.New("formula evaluation failed")
    ErrDuplicateEvent     = errors.New("event already processed (idempotency)")

    ErrCacheMiss          = errors.New("cache miss")
)
```

---

## 11. Configuration Design

```go
// cmd/engine/config.go
type Config struct {
    HTTPPort       int    `env:"HTTP_PORT"        default:"8081"`
    ServiceName    string `env:"SERVICE_NAME"     default:"engine"`
    NATSUrl        string `env:"NATS_URL"         required:"true"`
    NATSStream     string `env:"NATS_STREAM"      default:"EVENTS"`
    NATSConsumer   string `env:"NATS_CONSUMER"    default:"pricing-engine"`
    RedisAddr      string `env:"REDIS_ADDR"       required:"true"`
    DatabaseURL    string `env:"DATABASE_URL"     required:"true"`
    WorkerPoolSize int    `env:"WORKER_POOL_SIZE" default:"50"`
    LogLevel       string `env:"LOG_LEVEL"        default:"info"`
    CacheTTLSecs   int    `env:"CACHE_TTL_SECS"   default:"300"`
}
```

---

## 12. Local Development Infrastructure

### `docker-compose.yml`

```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: billing
      POSTGRES_USER: billing
      POSTGRES_PASSWORD: billing
    ports: ["5432:5432"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U billing"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 5

  nats:
    image: nats:2.10-alpine
    command: ["-js", "-m", "8222"]
    ports:
      - "4222:4222"
      - "8222:8222"
    healthcheck:
      test: ["CMD-SHELL", "wget -qO- http://localhost:8222/healthz || exit 1"]
      interval: 5s
      timeout: 3s
      retries: 5
```

### `Makefile`

```makefile
.PHONY: up down build test lint migrate migrate-down tidy

up:
	docker compose up -d

down:
	docker compose down

build:
	go build ./cmd/...

test:
	go test ./... -race -count=1

lint:
	golangci-lint run ./...

migrate:
	go run github.com/golang-migrate/migrate/v4/cmd/migrate \
		-path db/migrations \
		-database "$$DATABASE_URL" up

migrate-down:
	go run github.com/golang-migrate/migrate/v4/cmd/migrate \
		-path db/migrations \
		-database "$$DATABASE_URL" down 1

tidy:
	go mod tidy
```

---

## 13. Key Dependencies

| Package | Version | Purpose |
|---|---|---|
| `github.com/google/uuid` | v1.6.0 | UUID generation |
| `github.com/shopspring/decimal` | v1.4.0 | Precise monetary arithmetic |
| `github.com/nats-io/nats.go` | v1.36.0 | NATS JetStream client |
| `github.com/jackc/pgx/v5` | v5.6.0 | PostgreSQL driver |
| `github.com/redis/go-redis/v9` | v9.6.1 | Redis client |
| `github.com/golang-migrate/migrate/v4` | v4.17.1 | Database migrations |
| `google.golang.org/cel-go` | v0.20.1 | CEL formula engine |

All versions are pinned. No `latest` or open ranges.
