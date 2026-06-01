---
title: "ADR-0002: Clean Architecture as the Structural Pattern"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["architecture", "clean-architecture", "design-pattern", "dependency-rule"]
supersedes: ""
superseded_by: ""
---

# ADR-0002: Clean Architecture as the Structural Pattern

## Status

Accepted

## Context

The platform consists of three services (Ingress, Pricing Engine, Admin API) that share domain concepts (Product, Tariff, UsageEvent) but have different infrastructure dependencies. Without a clear structural pattern:

- Business logic risks becoming coupled to HTTP handlers, database drivers, or NATS clients
- Testing use cases requires spinning up real infrastructure
- Swapping infrastructure components (e.g., changing the DB driver) would require changes throughout the codebase
- Domain rules (e.g., "no DB on hot path") are hard to enforce without explicit layer boundaries

The team needs a pattern that enforces separation of concerns, enables unit testing of business logic in isolation, and makes the dependency direction explicit and verifiable.

## Decision

All services adopt **Clean Architecture** with four explicit layers enforced via Go package structure:

1. **Domain** (`internal/domain/`) — entities, value objects, repository interfaces, domain errors. Zero external dependencies.
2. **Use Cases** (`internal/usecase/`) — business logic interactors. Depend only on domain interfaces.
3. **Adapters** (`internal/adapter/`) — HTTP handlers, NATS publishers/subscribers, repository implementations.
4. **Infrastructure** (`internal/infrastructure/`) — framework wiring, driver initialization, server lifecycle.

**Dependency rule:** dependencies point inward only. `infrastructure → adapter → usecase → domain`. The domain layer imports nothing outside Go stdlib.

Dependency injection is performed exclusively in each service's `main.go`.

## Consequences

### Positive

- **POS-001**: Use cases can be unit-tested with mock repository implementations without any real infrastructure (no DB, no NATS, no Redis required in unit tests).
- **POS-002**: The domain layer is portable — it can be imported by any service without pulling in infrastructure dependencies.
- **POS-003**: Infrastructure components (e.g., PostgreSQL driver) can be swapped by replacing only the adapter layer implementation, leaving use cases and domain untouched.
- **POS-004**: The dependency rule is mechanically enforceable: if `internal/domain` imports `pgx`, the build fails — no runtime surprises.

### Negative

- **NEG-001**: More files and packages than a flat structure. A simple CRUD operation spans handler → use case → repository interface → repository implementation.
- **NEG-002**: Requires discipline to avoid "leaking" infrastructure types (e.g., `pgx.Row`) into use cases. Code reviews must enforce this.
- **NEG-003**: Dependency injection in `main.go` can become verbose for services with many dependencies. A DI framework may be needed as the codebase grows.

## Alternatives Considered

### Flat Package Structure (MVC-style)

- **ALT-001**: **Description**: Single `handlers/`, `models/`, `services/` structure. Common in smaller Go projects.
- **ALT-002**: **Rejection Reason**: Does not enforce the dependency rule. Business logic tends to leak into handlers; DB types leak into business logic. Difficult to test without real infrastructure.

### Hexagonal Architecture (Ports & Adapters)

- **ALT-003**: **Description**: Equivalent conceptual model to Clean Architecture with different naming (ports = interfaces, adapters = implementations).
- **ALT-004**: **Rejection Reason**: Functionally equivalent to the chosen approach. Clean Architecture naming (`domain`, `usecase`, `adapter`) is more widely understood in the Go community and maps directly to the project's package structure.

### Domain-Driven Design (DDD) with Aggregates

- **ALT-005**: **Description**: Full DDD with aggregates, domain events, and bounded contexts as separate modules.
- **ALT-006**: **Rejection Reason**: Adds significant complexity (aggregate roots, domain event buses) that is not justified for the MVP scope. Clean Architecture provides sufficient structure without DDD overhead.

## Implementation Notes

- **IMP-001**: The `internal/domain` package must never import any package outside Go stdlib. This is enforced by `golangci-lint` with the `depguard` linter.
- **IMP-002**: Repository interfaces are defined in `internal/domain/repository/`, one file per aggregate root.
- **IMP-003**: All use case constructors accept interfaces, never concrete types: `func NewPriceEventUseCase(tariffRepo repository.TariffRepository, cache repository.CacheRepository) *PriceEventUseCase`.
- **IMP-004**: Success criterion: any use case can be fully unit-tested with only in-memory mock implementations, with zero infrastructure setup.

## References

- **REF-001**: [spec: 00-project-foundation/design.md — Section 1: Architecture Layers](./../.kiro/specs/00-project-foundation/design.md)
- **REF-002**: [Clean Architecture by Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- **REF-003**: [spec: 00-project-foundation/requirements.md — REQ-02](./../.kiro/specs/00-project-foundation/requirements.md)
