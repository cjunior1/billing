# Requirements — Pricing Engine

## Overview

The Pricing Engine is the core of the platform. It subscribes to NATS `events.raw`, resolves the applicable pricing rule for each event, executes the CEL formula, and publishes the result to `events.billed`. It must handle tens of thousands of events per second using Go goroutines, reading all hot-path data exclusively from Redis.

## Requirements

### REQ-01: NATS Subscription & Worker Pool

**User Story:** As the system, I want the Pricing Engine to consume events from NATS concurrently so that it can sustain high throughput without falling behind.

#### Acceptance Criteria

- [ ] The engine subscribes to NATS JetStream stream `EVENTS`, subject `events.raw`, using a durable consumer named `pricing-engine`
- [ ] A configurable worker pool processes messages concurrently (default: `WORKER_POOL_SIZE=50`, configurable via env)
- [ ] Each worker processes one message at a time; the pool processes up to N messages in parallel
- [ ] Messages are acknowledged (`Ack`) only after successful processing or routing to DLQ
- [ ] On worker panic, the message is `Nak`'d and the panic is logged — the worker is restarted
- [ ] The engine tracks in-flight message count and exposes it as a metric

### REQ-02: Tariff Eligibility Resolution

**User Story:** As the system, I want to determine which pricing rule applies to an incoming event so that the correct formula is used for calculation.

#### Acceptance Criteria

- [ ] Eligibility is determined by: `product_code` match + `occurred_at` falls within tariff `valid_from`/`valid_to`
- [ ] The active tariff is fetched from Redis key `tariff:{product_code}:active` (pre-computed by the catalog service)
- [ ] If no active tariff is found in Redis, the engine attempts a fallback read from PostgreSQL (once, with a 200ms timeout)
- [ ] If no tariff is found after fallback, the event is routed to `events.dlq` with error code `NO_TARIFF_FOUND`
- [ ] Eligibility resolution must complete in < 5ms under normal cache-hit conditions

### REQ-03: Variable Resolution

**User Story:** As the system, I want to build the full variable context for a CEL formula so that all referenced values are available at evaluation time.

#### Acceptance Criteria

- [ ] The variable context is assembled from three sources, in this priority order (later overrides earlier):
  1. Event payload fields: `amount`, `product_code`, `merchant_id`, `occurred_at`, and all `metadata` keys
  2. Volume tier resolution: `tier_rate` — the unit price for the current usage volume
  3. Lookup table values: accessible as `lookup.<table_name>.<key>`
- [ ] Volume tier is resolved by fetching current usage count for `(merchant_id, product_code, billing_period)` from Redis
- [ ] Lookup values are fetched from Redis key `lookup:{table_name}` (a hash map)
- [ ] If a variable referenced in the formula cannot be resolved, the event is routed to DLQ with error `UNRESOLVED_VARIABLE`
- [ ] Variable resolution must complete in < 10ms under normal cache-hit conditions

### REQ-04: CEL Formula Execution

**User Story:** As the system, I want to evaluate CEL formulas safely and deterministically so that pricing calculations are correct and cannot be exploited.

#### Acceptance Criteria

- [ ] CEL programs are compiled once at startup (or on cache refresh) and cached in memory — not recompiled per event
- [ ] Formula evaluation is sandboxed: no I/O, no network calls, no side effects
- [ ] The result of a formula must be a numeric type (`double` or `int`); non-numeric results are treated as errors
- [ ] Formula evaluation timeout: 100ms — expressions exceeding this are aborted and routed to DLQ with `FORMULA_TIMEOUT`
- [ ] CEL evaluation errors (type mismatch, division by zero, etc.) are caught and routed to DLQ with `FORMULA_ERROR`
- [ ] The compiled CEL environment supports: arithmetic operators, comparison operators, string functions, and conditional expressions (`?:`)

### REQ-05: Result Publishing

**User Story:** As the system, I want to publish enriched billed events to NATS so that downstream systems can consume the pricing results.

#### Acceptance Criteria

- [ ] On successful calculation, the engine publishes to NATS subject `events.billed` with the following envelope:
  ```json
  {
    "billed_event_id": "uuid",
    "usage_event_id": "uuid",
    "product_code": "string",
    "merchant_id": "string",
    "original_amount": 0.00,
    "result_amount": 0.00,
    "tariff_id": "uuid",
    "formula_used": "CEL expression string",
    "tier_applied": { "min_qty": 0, "max_qty": 100, "unit_price": 1.00 },
    "input_vars": { "key": "value" },
    "billed_at": "ISO8601"
  }
  ```
- [ ] The billed event is also persisted to PostgreSQL table `billed_events` asynchronously (non-blocking to the main flow)
- [ ] Publishing to NATS uses `AckExplicit` — the engine waits for NATS server acknowledgment before `Ack`'ing the source message

### REQ-06: Dead Letter Queue (DLQ)

**User Story:** As an operator, I want failed events to be captured in a DLQ so that I can inspect, fix, and replay them without losing data.

#### Acceptance Criteria

- [ ] Failed events are published to NATS subject `events.dlq` with the following envelope:
  ```json
  {
    "dlq_event_id": "uuid",
    "original_event": { ...original UsageEvent... },
    "error_code": "NO_TARIFF_FOUND | UNRESOLVED_VARIABLE | FORMULA_ERROR | FORMULA_TIMEOUT | INTERNAL_ERROR",
    "error_message": "human-readable description",
    "failed_at": "ISO8601",
    "retry_count": 0
  }
  ```
- [ ] DLQ events do **not** block or slow down the main processing pipeline
- [ ] DLQ events are persisted to PostgreSQL table `dlq_events` for audit and replay
- [ ] A `POST /admin/dlq/{dlq_event_id}/replay` endpoint re-publishes the original event to `events.raw`

### REQ-07: Idempotency Guard

**User Story:** As the system, I want to prevent duplicate billing when the same event is reprocessed so that merchants are never charged twice.

#### Acceptance Criteria

- [ ] Before processing, the engine checks Redis key `processed:{event_id}` (TTL: 72 hours)
- [ ] If the key exists, the message is `Ack`'d and skipped — no re-calculation, no re-publish
- [ ] After successful processing, `processed:{event_id}` is set in Redis with a 72-hour TTL
- [ ] The idempotency check must complete in < 2ms

### REQ-08: Observability

**User Story:** As an operator, I want metrics and structured logs from the Pricing Engine so that I can monitor throughput, latency, and error rates.

#### Acceptance Criteria

- [ ] The following Prometheus metrics are exposed on `GET /metrics`:
  - `pricing_engine_events_processed_total` (counter, labels: `status=success|dlq`)
  - `pricing_engine_processing_duration_seconds` (histogram, labels: `stage=eligibility|variables|formula|publish`)
  - `pricing_engine_worker_pool_in_flight` (gauge)
  - `pricing_engine_cache_hits_total` / `pricing_engine_cache_misses_total` (counters)
- [ ] Each processed event emits a structured log entry with: `event_id`, `product_code`, `merchant_id`, `duration_ms`, `status`
- [ ] `GET /health/live` and `GET /health/ready` endpoints follow the same contract as the Ingress Service
