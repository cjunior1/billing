---
inclusion: always
---

# Tech Stack

## Language & Runtime

- **Go (Golang)** — the only language used in this project
- Write idiomatic Go; avoid unnecessary abstractions and over-engineering
- Use `errgroup`, `sync`, and channels for concurrency — no third-party concurrency frameworks

## Core Infrastructure

| Component | Technology |
|---|---|
| Messaging | **NATS JetStream** |
| Primary DB | **PostgreSQL** |
| Cache / Hot path | **Redis** |
| Formula engine | **CEL (Common Expression Language)** |

## Key Libraries (to be pinned on first use)

- `google/cel-go` — CEL formula evaluation
- `nats-io/nats.go` — NATS JetStream client
- `jackc/pgx` — PostgreSQL driver (prefer over `database/sql` for performance)
- `redis/go-redis` — Redis client
- Prometheus client (`prometheus/client_golang`) — metrics instrumentation
- OpenTelemetry Go SDK — distributed tracing

> Pin all dependencies to exact versions in `go.mod`. Prefer well-known, actively maintained libraries.

## Build & Tooling

```bash
# Install dependencies
go mod download

# Build
go build ./...

# Run tests
go test ./...

# Lint (golangci-lint required)
golangci-lint run

# Format
gofmt -w .
# or
goimports -w .
```

## Architecture Rules

- **No PostgreSQL on the hot path** — any code triggered by an incoming event must only read from Redis
- **Dependency injection via constructors** — no global state or `init()` side effects
- **Error wrapping** — always use `fmt.Errorf("context: %w", err)`; propagate failures to DLQ rather than silently dropping
- **Idempotency** — every event carries a stable unique ID; deduplication must be enforced at the ingress layer
- **CEL safety** — validate formula strings before storing; never evaluate arbitrary code
- **Observability from day one** — instrument structured logging (`slog` or `zap`), Prometheus metrics, and OpenTelemetry traces in all services

## Code Style

- Follow standard Go conventions (`gofmt`, `golangci-lint`)
- Package names: short, lowercase, no underscores
- Exported types and functions must have godoc comments
- Prefer table-driven tests; use `testify` for assertions
- Keep HTTP/gRPC handlers thin — delegate business logic to domain packages
