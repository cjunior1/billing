# Requirements — Project Foundation & Clean Architecture Setup

## Overview

Establish the Go project structure, module layout, shared infrastructure, and cross-cutting concerns that all other services will build upon. This spec defines the skeleton that enforces Clean Architecture boundaries across the entire codebase.

## Requirements

### REQ-01: Go Module & Project Layout

**User Story:** As a developer, I want a well-organized Go project layout so that I can navigate the codebase and understand boundaries at a glance.

#### Acceptance Criteria

- [ ] Go module initialized as `github.com/cjunior1/billing`
- [ ] Project follows the standard Go layout with the following top-level directories:
  - `cmd/` — entry points (one per runnable service)
  - `internal/` — all private application code
  - `pkg/` — shared, reusable packages safe for external use
  - `docs/` — documentation and planning artifacts
- [ ] Each service under `cmd/` has its own `main.go` with minimal bootstrap logic
- [ ] No circular imports between packages

### REQ-02: Clean Architecture Layer Enforcement

**User Story:** As a developer, I want clear layer boundaries so that business logic is never coupled to infrastructure concerns.

#### Acceptance Criteria

- [ ] Four layers are enforced via package structure:
  - `domain/` — entities, value objects, domain errors, repository interfaces
  - `usecase/` (or `application/`) — use case interactors, input/output ports
  - `adapter/` — controllers, presenters, repository implementations, messaging adapters
  - `infrastructure/` — framework wiring, DB drivers, NATS client, Redis client, HTTP server
- [ ] Domain layer has **zero** external dependencies (no DB, no HTTP, no NATS imports)
- [ ] Use cases depend only on domain interfaces, never on concrete infrastructure
- [ ] Dependency injection is done at the `main.go` / bootstrap level

### REQ-03: Configuration Management

**User Story:** As an operator, I want all service configuration to come from environment variables so that the application is 12-factor compliant.

#### Acceptance Criteria

- [ ] Configuration is loaded from environment variables at startup
- [ ] A `config` package provides a typed `Config` struct for each service
- [ ] Sensible defaults are defined for non-sensitive values
- [ ] Missing required variables (e.g., DB URL, NATS URL) cause a clear startup error
- [ ] No secrets are hardcoded or committed to the repository

### REQ-04: Structured Logging

**User Story:** As an operator, I want structured JSON logs so that I can query and correlate log entries in production.

#### Acceptance Criteria

- [ ] All services use `slog` (Go standard library) for structured logging
- [ ] Log level is configurable via environment variable (`LOG_LEVEL`)
- [ ] Each log entry includes at minimum: `level`, `time`, `msg`, `service`, `trace_id` (when available)
- [ ] No `fmt.Println` or `log.Printf` calls in application code

### REQ-05: Error Handling Conventions

**User Story:** As a developer, I want consistent error handling patterns so that errors are informative and traceable.

#### Acceptance Criteria

- [ ] Domain errors are defined as typed sentinel errors or custom error types in the `domain` package
- [ ] Errors are wrapped with context using `fmt.Errorf("...: %w", err)` at each layer boundary
- [ ] HTTP and NATS handlers translate domain errors to appropriate response codes/messages
- [ ] Panics are recovered at the top-level handler and logged as errors

### REQ-06: Shared Domain Entities

**User Story:** As a developer, I want core domain entities defined once and shared across services so that there is a single source of truth.

#### Acceptance Criteria

- [ ] The following entities are defined in `internal/domain/`:
  - `Product` — id, name, status (active/inactive), created_at, updated_at
  - `Tariff` — id, product_id, formula (CEL string), valid_from, valid_to, status
  - `VolumeTier` — id, tariff_id, min_qty, max_qty, unit_price
  - `LookupTable` — id, name, description
  - `LookupEntry` — id, lookup_table_id, key, value
  - `UsageEvent` — id, product_id, merchant_id, amount, metadata (map), occurred_at, ingested_at
  - `BilledEvent` — id, usage_event_id, tariff_id, formula_used, input_vars, result_amount, billed_at
- [ ] Each entity has a corresponding repository interface in `internal/domain/`
- [ ] Value objects (e.g., `Money`, `EventStatus`) are immutable and validated on construction

### REQ-07: Docker & Local Development

**User Story:** As a developer, I want a single command to spin up all infrastructure dependencies locally so that I can develop without manual setup.

#### Acceptance Criteria

- [ ] `docker-compose.yml` at the project root starts: PostgreSQL, Redis, NATS JetStream
- [ ] Each service in `docker-compose.yml` has a health check
- [ ] A `Makefile` provides the following targets:
  - `make up` — start infrastructure
  - `make down` — stop infrastructure
  - `make build` — build all Go binaries
  - `make test` — run all tests
  - `make lint` — run golangci-lint
  - `make migrate` — run database migrations
