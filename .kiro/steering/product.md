---
inclusion: always
---

# Product Overview

A **flexible, high-performance billing/pricing platform** (Plataforma de Tarifação) built entirely in **Golang** with an **event-driven architecture (EDA)**. It ingests usage events, correlates them with configurable products and pricing rules, and calculates charges via a dynamic formula engine. **NATS JetStream** is the messaging backbone.

---

## Core Domains

### 1. Product & Pricing Management
- Full CRUD for products and billable services
- Multiple tariffs per product with temporal validity (start/end dates)
- Volume tiers and price bands (e.g., 0–100 txns = R$1.00; 101–500 = R$0.80)
- Reference/lookup tables for auxiliary values (interchange rates, regional taxes)

### 2. Pricing Engine (Formula Engine)
- Formulas written in **CEL (Common Expression Language)**: e.g., `(event.amount * tier_rate) + lookup.fixed_fee`
- Variables resolved from: event payload + product parameters + Redis-cached lookup data
- Eligibility evaluation: selects the applicable pricing rule based on `product_id`, `merchant_id`, and event date
- **Hard rule: zero PostgreSQL queries during event processing** — all runtime reads come from Redis

### 3. Ingress Service (Event Intake)
- **Real-time path**: REST or gRPC endpoint — validates schema, assigns a unique event ID, publishes to `events.raw`
- **Batch path**: accepts CSV/JSONLines files, splits into individual events, publishes to `events.raw` with rate limiting
- Both paths must be idempotent — duplicate submissions must not produce duplicate events downstream

### 4. Admin API / UI
- CRUD endpoints for Products, Tariffs, Parameters, and Lookup tables
- Formula/rule editor with CEL syntax validation (use `monaco-editor` or equivalent; no visual block builders in MVP)

---

## Data Flow

```
External System / Batch Upload
        │
        ▼
  Ingress Service ──► NATS: events.raw
        │
        ▼
  Pricing Engine (goroutines)
    ├── Redis (rules, formulas, lookups)  ← hot path, read-only
    ├── NATS: events.billed               ← success
    └── NATS: events.dlq                  ← failure / retry
        │
        ▼
  External Billing / Reporting Systems
```

---

## NATS Topics

| Topic | Purpose |
|---|---|
| `events.raw` | All incoming usage events (real-time and batch) |
| `events.billed` | Successfully priced events for downstream consumers |
| `events.dlq` | Failed events queued for replay; must never block the main pipeline |

---

## Persistence

| Store | Role |
|---|---|
| **PostgreSQL** | Source of truth — products, tariffs, formulas, lookup tables |
| **Redis** | Runtime cache for the Pricing Engine — synchronized from PostgreSQL; never written to by the engine |

Cache invalidation/sync strategy must be defined per domain entity. The Pricing Engine must treat Redis as read-only.

---

## Non-Functional Requirements

| Concern | Requirement |
|---|---|
| Throughput | Pricing Engine targets tens of thousands of events/second using goroutines |
| Latency | Hot-path reads from Redis only — no synchronous DB calls during event processing |
| Idempotency | Duplicate or replayed events must never produce duplicate charges |
| Formula safety | CEL provides deterministic, linear-time evaluation — no arbitrary code execution |
| Error isolation | Failed events route to `events.dlq`; the main pipeline must never block |
| Observability | Structured logging, metrics (Prometheus), and distributed tracing should be instrumented from the start |

---

## Architecture Patterns & Coding Rules

- **Language**: Go — idiomatic Go style; no unnecessary abstractions
- **Concurrency**: goroutines + channels for the Pricing Engine pipeline; use `errgroup` or `sync` primitives where appropriate
- **No DB on hot path**: any code path triggered by an incoming event must not call PostgreSQL
- **Dependency injection**: prefer constructor injection; avoid global state
- **Error handling**: wrap errors with context (`fmt.Errorf("...: %w", err)`); propagate to DLQ rather than silently dropping
- **CEL formulas**: treat formula strings as untrusted input — validate before storing; never `eval` arbitrary code
- **Idempotency keys**: every event must carry a stable unique ID used for deduplication checks

---

## Target Users

| User | Interaction |
|---|---|
| **Admin users** | Configure products, pricing rules, formulas, and lookup tables via Admin UI/API |
| **External systems** | Push usage events via Ingress API (real-time) or batch upload |
| **Downstream systems** | Consume processed events from `events.billed` |
