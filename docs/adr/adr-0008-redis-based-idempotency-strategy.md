---
title: "ADR-0008: Redis-Based Idempotency Strategy for Event Processing"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["idempotency", "redis", "event-processing", "reliability", "billing"]
supersedes: ""
superseded_by: ""
---

# ADR-0008: Redis-Based Idempotency Strategy for Event Processing

## Status

Accepted

## Context

In a distributed event-driven system, events can be delivered more than once due to:

- Network retries from external systems submitting events to the Ingress API
- NATS redelivery when the Pricing Engine crashes after processing but before acknowledging the message
- Manual DLQ replay operations that re-publish events to `events.raw`

In a billing system, processing the same event twice means charging a merchant twice — a critical correctness failure. The idempotency strategy must:

- Prevent duplicate charges at the Pricing Engine level
- Prevent duplicate NATS publishes at the Ingress level
- Be fast enough to not add significant latency to the hot path (< 2ms)
- Handle concurrent duplicate submissions safely (atomic check-and-set)
- Survive Pricing Engine restarts (the guard must be durable across process restarts)

## Decision

A **two-layer Redis-based idempotency strategy** is used:

**Layer 1 — Ingress (submission deduplication):**
- The Ingress API accepts an optional `Idempotency-Key` header (UUID)
- On receipt, `SETNX idempotency:{key} {event_id}` is called with a 24-hour TTL
- If the key already exists, the original `event_id` is returned without re-publishing to NATS
- If no `Idempotency-Key` is provided, the event is always published (caller responsibility)

**Layer 2 — Pricing Engine (processing deduplication):**
- Before processing any event, the engine checks `GET processed:{event_id}`
- If the key exists, the NATS message is `Ack`'d and skipped — no recalculation
- After successful processing, `SET processed:{event_id} 1 EX 259200` (72-hour TTL) is called
- The `SETNX` operation is atomic — concurrent workers processing the same event_id will have exactly one proceed and the rest skip

## Consequences

### Positive

- **POS-001**: Redis `SETNX` is atomic — no race condition is possible when multiple Pricing Engine workers receive the same event simultaneously (e.g., after a NATS redelivery).
- **POS-002**: The idempotency check completes in < 1ms (Redis GET), adding negligible latency to the hot path.
- **POS-003**: The 72-hour TTL on `processed:{event_id}` covers the NATS redelivery window and manual DLQ replay scenarios without requiring permanent storage.
- **POS-004**: The two-layer approach handles both submission-level and processing-level duplicates independently, providing defense in depth.
- **POS-005**: Replayed DLQ events carry the original `event_id`, so the idempotency guard automatically prevents double billing on replay.

### Negative

- **NEG-001**: If Redis is unavailable, the idempotency check fails. The system must decide: fail open (process without idempotency check, risking duplicates) or fail closed (reject the event, risking data loss). The chosen behavior is **fail closed** — events are routed to DLQ if the idempotency check cannot be performed.
- **NEG-002**: The 72-hour TTL means that if the same event is replayed more than 72 hours after initial processing, it will be processed again. This is an acceptable trade-off for the MVP; a longer TTL or permanent storage can be added later.
- **NEG-003**: The idempotency key is the `event_id` UUID. If the Ingress Service generates a new UUID for a retry (i.e., the caller does not provide an `Idempotency-Key` header), the deduplication at Layer 1 is bypassed. Callers must be documented to use `Idempotency-Key` for safe retries.

## Alternatives Considered

### PostgreSQL-Based Idempotency (unique constraint on event_id)

- **ALT-001**: **Description**: Use a `UNIQUE` constraint on `billed_events.usage_event_id` to prevent duplicate billing records. Attempt to insert; catch unique violation as a duplicate signal.
- **ALT-002**: **Rejection Reason**: PostgreSQL is not on the hot path. A DB round-trip for every event (even just a unique check) would add 5–20ms of latency and saturate the connection pool at high throughput. Redis provides the same guarantee in < 1ms.

### NATS Exactly-Once Delivery (JetStream Deduplication)

- **ALT-003**: **Description**: NATS JetStream supports message deduplication via a `Nats-Msg-Id` header. Messages with the same ID within a configurable window are deduplicated at the broker level.
- **ALT-004**: **Rejection Reason**: NATS deduplication only prevents duplicate delivery to the consumer — it does not protect against the Pricing Engine processing a message and crashing before acknowledging it (the message is redelivered and processed again). Application-level idempotency is still required. Using both would add complexity without eliminating the need for the Redis guard.

### In-Memory Bloom Filter

- **ALT-005**: **Description**: Use a probabilistic Bloom filter in the Pricing Engine's process memory to check for recently processed event IDs.
- **ALT-006**: **Rejection Reason**: In-memory state is lost on process restart, which is exactly the scenario (crash + redelivery) that idempotency must protect against. A Bloom filter also has false positives — it could incorrectly mark a new event as already processed.

## Implementation Notes

- **IMP-001**: The `SETNX` call in the Pricing Engine must be performed before any processing begins, not after. The sequence is: check → process → set (not: process → set → check).
- **IMP-002**: The `processed:{event_id}` key must be set only after the NATS `events.billed` publish is confirmed (after `AckExplicit`). Setting it before publish could mark an event as processed even if the publish fails.
- **IMP-003**: The Ingress Service must document the `Idempotency-Key` header in its API documentation and recommend its use for all retry-capable clients.
- **IMP-004**: The DLQ replay endpoint (`POST /api/v1/dlq/{id}/replay`) must pass the original `event_id` in the replayed event envelope, not generate a new UUID.
- **IMP-005**: Success criterion: zero duplicate `billed_events` records in PostgreSQL after a 72-hour soak test with 10% duplicate event injection.

## References

- **REF-001**: [spec: 02-ingress-service/requirements.md — REQ-03: Idempotency Key Support](./../.kiro/specs/02-ingress-service/requirements.md)
- **REF-002**: [spec: 03-pricing-engine/requirements.md — REQ-07: Idempotency Guard](./../.kiro/specs/03-pricing-engine/requirements.md)
- **REF-003**: ADR-0005 — Redis as the Runtime Cache Layer
- **REF-004**: PRD RNF-04 — Idempotência
