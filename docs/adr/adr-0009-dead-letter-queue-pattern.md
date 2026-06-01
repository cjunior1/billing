---
title: "ADR-0009: Dead Letter Queue Pattern for Failed Event Handling"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["dlq", "error-handling", "reliability", "nats", "event-driven"]
supersedes: ""
superseded_by: ""
---

# ADR-0009: Dead Letter Queue Pattern for Failed Event Handling

## Status

Accepted

## Context

The Pricing Engine processes events from `events.raw`. Some events will fail to be priced due to:

- No active tariff found for the product (`NO_TARIFF_FOUND`)
- A formula variable that cannot be resolved (`UNRESOLVED_VARIABLE`)
- A CEL formula evaluation error (type mismatch, division by zero) (`FORMULA_ERROR`)
- A formula that exceeds the 100ms evaluation timeout (`FORMULA_TIMEOUT`)
- Internal errors (Redis unavailable, unexpected panic) (`INTERNAL_ERROR`)

The system must decide what to do with these failed events. Options are:

1. **Discard**: drop the event and log the error
2. **Retry in-place**: re-attempt processing immediately or after a delay
3. **Dead Letter Queue**: route to a separate topic for later inspection and replay

The choice has significant implications for data loss, operational visibility, and pipeline throughput.

## Decision

Failed events are routed to a **Dead Letter Queue (DLQ)** implemented as a NATS JetStream subject `events.dlq`. The DLQ event envelope includes the original event payload, error code, error message, and retry count. DLQ events are also persisted to the `dlq_events` PostgreSQL table for audit and replay.

The main processing pipeline (`events.raw`) is **never blocked** by DLQ routing — the DLQ publish is fire-and-forget from the perspective of the main worker. The original NATS message is `Ack`'d after the DLQ event is published.

Operators can replay DLQ events via `POST /api/v1/dlq/{id}/replay`, which re-publishes the original event to `events.raw` with the original `event_id` (idempotency guard prevents double billing).

## Consequences

### Positive

- **POS-001**: Failed events are never silently discarded — they are preserved in both NATS (`events.dlq`) and PostgreSQL (`dlq_events`) for full audit trail and replay capability.
- **POS-002**: The main processing pipeline is never blocked by failed events. A batch of 1,000 events where 10 fail will have the 10 failures routed to DLQ while the remaining 990 are processed normally.
- **POS-003**: The DLQ pattern decouples error recovery from the hot path. Operators can fix the root cause (e.g., add a missing lookup entry) and then replay the failed events without any code changes.
- **POS-004**: The `retry_count` field on DLQ events enables operators to identify events that have been replayed multiple times, indicating a systemic issue rather than a transient one.
- **POS-005**: Structured error codes (`NO_TARIFF_FOUND`, `FORMULA_ERROR`, etc.) enable automated alerting and dashboards segmented by failure type.

### Negative

- **NEG-001**: DLQ events require manual operator intervention to replay. There is no automatic retry mechanism in the MVP. High DLQ volume requires operational attention.
- **NEG-002**: If the DLQ publish itself fails (NATS unavailable), the event is lost. The system must decide: `Nak` the original message (causing redelivery and potential infinite loop) or `Ack` and log the loss. The chosen behavior is to `Nak` with a backoff, accepting the risk of redelivery.
- **NEG-003**: The `dlq_events` PostgreSQL table grows unboundedly. A retention policy (e.g., delete replayed events older than 30 days) must be implemented before production.

## Alternatives Considered

### Discard and Log

- **ALT-001**: **Description**: Log the error and `Ack` the message. The event is permanently lost.
- **ALT-002**: **Rejection Reason**: Unacceptable for a billing system. A lost event means a merchant is not charged for a transaction. Even if the failure rate is 0.01%, at high volume this represents significant revenue loss.

### Immediate Retry with Backoff

- **ALT-003**: **Description**: `Nak` the message with a delay, allowing NATS to redeliver it after a backoff period. Retry up to N times before routing to DLQ.
- **ALT-004**: **Rejection Reason**: Most failures (missing tariff, invalid formula) are not transient — retrying immediately will produce the same error. Retries consume worker capacity without benefit. The DLQ pattern is more appropriate: fix the root cause, then replay.

### Separate Retry Queue with Exponential Backoff

- **ALT-005**: **Description**: Route failed events to a `events.retry` topic with exponential backoff (1s, 5s, 30s, 5min). After N retries, route to DLQ.
- **ALT-006**: **Rejection Reason**: Adds complexity (retry queue management, backoff state tracking) without benefit for the primary failure modes (configuration errors). Transient failures (Redis unavailable) are better handled by the Pricing Engine's circuit breaker, not by message-level retries.

## Implementation Notes

- **IMP-001**: The DLQ publish must be non-blocking from the main worker's perspective. Use a buffered channel or goroutine to publish to `events.dlq` without holding the main worker.
- **IMP-002**: The `dlq_events` PostgreSQL insert must happen asynchronously (same pattern as `billed_events`) to avoid blocking the DLQ publish on DB latency.
- **IMP-003**: Prometheus counter `pricing_engine_events_processed_total{status="dlq"}` must be incremented for every DLQ routing, segmented by `error_code` label.
- **IMP-004**: The DLQ replay endpoint must validate that the DLQ event's `replayed_at` is null before replaying, to prevent accidental double-replay.
- **IMP-005**: Success criterion: zero events silently discarded; all processing failures result in a DLQ record with a non-null `error_code` and `original_event`.

## References

- **REF-001**: [spec: 03-pricing-engine/requirements.md — REQ-06: Dead Letter Queue](./../.kiro/specs/03-pricing-engine/requirements.md)
- **REF-002**: [spec: 05-admin-api/requirements.md — REQ-03: DLQ Management Endpoints](./../.kiro/specs/05-admin-api/requirements.md)
- **REF-003**: ADR-0003 — NATS JetStream as the Message Broker
- **REF-004**: ADR-0008 — Redis-Based Idempotency Strategy
- **REF-005**: PRD RNF-06 — DLQ (Dead Letter Queue)
