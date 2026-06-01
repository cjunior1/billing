# Architecture Decision Records (ADRs)

This directory contains all Architecture Decision Records for the billing/pricing platform. ADRs document significant technical decisions, their context, rationale, and trade-offs.

## Index

| ADR | Title | Status | Tags |
|---|---|---|---|
| [ADR-0001](./adr-0001-golang-as-primary-language.md) | Go (Golang) as the Primary Backend Language | Accepted | language, performance, concurrency |
| [ADR-0002](./adr-0002-clean-architecture.md) | Clean Architecture as the Structural Pattern | Accepted | architecture, design-pattern, dependency-rule |
| [ADR-0003](./adr-0003-nats-jetstream-as-message-broker.md) | NATS JetStream as the Message Broker | Accepted | messaging, nats, event-driven |
| [ADR-0004](./adr-0004-postgresql-as-primary-database.md) | PostgreSQL as the Primary Relational Database | Accepted | database, postgresql, persistence |
| [ADR-0005](./adr-0005-redis-as-runtime-cache.md) | Redis as the Runtime Cache Layer | Accepted | cache, redis, performance, hot-path |
| [ADR-0006](./adr-0006-cel-as-formula-engine.md) | CEL (Common Expression Language) as the Formula Engine | Accepted | formula-engine, cel, security, sandbox |
| [ADR-0007](./adr-0007-decimal-arithmetic-for-monetary-values.md) | Decimal Arithmetic for Monetary Values | Accepted | financial, arithmetic, decimal, precision |
| [ADR-0008](./adr-0008-redis-based-idempotency-strategy.md) | Redis-Based Idempotency Strategy for Event Processing | Accepted | idempotency, redis, reliability |
| [ADR-0009](./adr-0009-dead-letter-queue-pattern.md) | Dead Letter Queue Pattern for Failed Event Handling | Accepted | dlq, error-handling, reliability, nats |

## Decision Dependency Map

```
ADR-0001 (Go)
    └── ADR-0002 (Clean Architecture)
            ├── ADR-0004 (PostgreSQL)
            │       └── ADR-0005 (Redis Cache)
            │               └── ADR-0008 (Idempotency)
            ├── ADR-0003 (NATS JetStream)
            │       └── ADR-0009 (DLQ Pattern)
            │               └── ADR-0008 (Idempotency)
            ├── ADR-0006 (CEL Formula Engine)
            │       └── ADR-0007 (Decimal Arithmetic)
            └── ADR-0007 (Decimal Arithmetic)
```

## How to Add a New ADR

1. Determine the next sequential number (e.g., `0010`)
2. Create the file: `adr-NNNN-[title-slug].md`
3. Use the template structure from any existing ADR
4. Set `status: "Proposed"` initially
5. Update this README index
6. After team review, update status to `Accepted` or `Rejected`

## ADR Lifecycle

```
Proposed → Accepted → (Superseded | Deprecated)
         ↘ Rejected
```

- **Proposed**: Under discussion, not yet binding
- **Accepted**: Binding — all new code must follow this decision
- **Rejected**: Considered and explicitly not adopted
- **Superseded**: Replaced by a newer ADR (link via `superseded_by` field)
- **Deprecated**: No longer relevant but kept for historical context
