---
title: "ADR-0001: Go (Golang) as the Primary Backend Language"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["language", "backend", "performance", "concurrency"]
supersedes: ""
superseded_by: ""
---

# ADR-0001: Go (Golang) as the Primary Backend Language

## Status

Accepted

## Context

The billing/pricing platform must process tens of thousands of usage events per second through a formula evaluation pipeline. The system requires:

- High concurrency with low memory overhead per concurrent unit
- Predictable, low-latency execution (< 50ms ingress, < 100ms formula evaluation)
- A single compiled binary per service for simple deployment
- Strong standard library support for HTTP, JSON, and concurrency primitives
- A language that enforces explicit error handling to prevent silent failures in financial calculations

The team has existing Go experience and the ecosystem provides mature libraries for all required infrastructure (NATS, PostgreSQL, Redis, CEL).

## Decision

All backend services (`cmd/ingress`, `cmd/engine`, `cmd/admin`) will be written exclusively in **Go 1.23+**. No other backend language will be introduced. The module path is `github.com/cjunior1/billing`.

## Consequences

### Positive

- **POS-001**: Goroutines provide lightweight concurrency (2KB stack vs ~1MB for OS threads), enabling the Pricing Engine worker pool to scale to thousands of concurrent event processors with minimal memory overhead.
- **POS-002**: Go's compiled binary model produces a single self-contained executable per service, simplifying Docker images and deployment pipelines.
- **POS-003**: Explicit error handling via return values (no exceptions) forces every error to be acknowledged at each layer boundary, which is critical for financial correctness.
- **POS-004**: The standard library covers HTTP servers, JSON encoding, context propagation, and sync primitives without additional dependencies.
- **POS-005**: Fast compile times support rapid iteration and short CI feedback loops.

### Negative

- **NEG-001**: Go's type system lacks generics depth compared to Rust or Haskell, requiring some boilerplate for generic data structures (mitigated by Go 1.18+ generics).
- **NEG-002**: No built-in decimal type — monetary arithmetic requires the `shopspring/decimal` library to avoid floating-point errors (see ADR-0007).
- **NEG-003**: The team must enforce code style discipline manually (via `golangci-lint`) since Go's tooling is opinionated but not exhaustive.

## Alternatives Considered

### Java / Spring Boot

- **ALT-001**: **Description**: Mature ecosystem with strong financial library support (e.g., `BigDecimal` built-in), widely used in fintech.
- **ALT-002**: **Rejection Reason**: JVM startup time and memory footprint are unsuitable for lightweight ingress services. Thread-per-request model requires more memory than goroutines for the target concurrency level.

### Rust

- **ALT-003**: **Description**: Maximum performance and memory safety guarantees; zero-cost abstractions.
- **ALT-004**: **Rejection Reason**: Steeper learning curve and longer development cycles would delay MVP delivery. Async ecosystem (Tokio) adds complexity. Go provides sufficient performance for the target throughput.

### Python / FastAPI

- **ALT-005**: **Description**: Rapid development, large ecosystem, familiar to many developers.
- **ALT-006**: **Rejection Reason**: GIL limits true parallelism; async Python adds complexity without matching Go's goroutine model. Performance insufficient for tens of thousands of events/second without significant infrastructure overhead.

## Implementation Notes

- **IMP-001**: All packages must follow idiomatic Go conventions enforced by `gofmt`, `goimports`, and `golangci-lint` with the project's `.golangci.yml` configuration.
- **IMP-002**: No `init()` functions with side effects; all initialization happens in `main()` via explicit constructor calls.
- **IMP-003**: Use `errgroup` for coordinating goroutine lifecycles; use `sync.WaitGroup` only for simple fan-out patterns.
- **IMP-004**: Success criterion: Pricing Engine sustains ≥ 10,000 events/second on a single instance with p99 latency < 200ms.

## References

- **REF-001**: [spec: 00-project-foundation/requirements.md — REQ-01, REQ-02](./../.kiro/specs/00-project-foundation/requirements.md)
- **REF-002**: [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- **REF-003**: PRD RNF-02 — Linguagem e Concorrência
