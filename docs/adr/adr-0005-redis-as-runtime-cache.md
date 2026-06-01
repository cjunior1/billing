---
title: "ADR-0005: Redis as the Runtime Cache Layer"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["cache", "redis", "performance", "hot-path", "idempotency"]
supersedes: ""
superseded_by: ""
---

# ADR-0005: Redis as the Runtime Cache Layer

## Status

Accepted

## Context

The Pricing Engine must process tens of thousands of events per second. Each event requires:

1. Resolving the active tariff (formula + volume tiers) for the product
2. Resolving lookup table values referenced in the formula
3. Checking whether the event has already been processed (idempotency guard)
4. Incrementing the usage counter for volume tier resolution

Querying PostgreSQL for each of these operations would introduce 5–50ms of latency per event and would saturate the database connection pool at high throughput. A caching layer is required to serve these reads in < 2ms.

Additionally, the Ingress Service needs sub-millisecond idempotency key lookups to avoid re-publishing duplicate events.

## Decision

**Redis 7** is the runtime cache layer. All hot-path reads in the Pricing Engine are served exclusively from Redis. PostgreSQL is never queried during event processing except as a fallback when a cache miss occurs for tariff resolution (with a 200ms timeout).

The Go client is **`redis/go-redis/v9`**. The Pricing Engine treats Redis as **read-only** — it never writes pricing rules or lookup data. Only the Admin API writes to Redis (cache sync after catalog changes).

The Redis key schema is:

| Key Pattern | Type | TTL | Owner |
|---|---|---|---|
| `tariff:{product_code}:active` | JSON string | 5 min | Admin API (write), Engine (read) |
| `lookup:{table_name}` | Hash | 5 min | Admin API (write), Engine (read) |
| `processed:{event_id}` | String | 72h | Engine (write + read) |
| `idempotency:{key}` | String | 24h | Ingress (write + read) |
| `batch:{batch_id}:status` | JSON string | 48h | Ingress (write + read) |
| `usage_count:{merchant}:{product}:{period}` | String | billing period | Engine (write + read) |

## Consequences

### Positive

- **POS-001**: Redis GET operations complete in < 1ms on localhost and < 2ms over a local network, enabling the Pricing Engine to resolve tariffs and lookups well within the latency budget.
- **POS-002**: Redis `SETNX` (set-if-not-exists) provides atomic idempotency key storage, preventing race conditions when multiple Ingress instances process the same event simultaneously.
- **POS-003**: Redis `INCR` is atomic and O(1), making it ideal for usage counter increments in the volume tier resolution path.
- **POS-004**: Separating the cache layer from PostgreSQL allows the Admin API to update pricing rules without any downtime — the Engine picks up new rules within the TTL window (max 5 minutes).
- **POS-005**: Redis Hash type for lookup tables (`HGETALL lookup:{table_name}`) loads all entries in a single round-trip, avoiding N+1 reads.

### Negative

- **NEG-001**: Redis is an in-memory store. A Redis restart without persistence (AOF/RDB) causes all cache keys to be lost, requiring a full cache rebuild from PostgreSQL before the Pricing Engine can process events.
- **NEG-002**: The 5-minute TTL on tariff and lookup keys creates a consistency window: a pricing rule change takes up to 5 minutes to propagate to the Engine without a manual cache refresh.
- **NEG-003**: Redis is a single point of failure for the MVP (single node). A Redis outage stops event processing. Redis Sentinel or Cluster must be added before production.
- **NEG-004**: The `usage_count` key TTL tied to the billing period requires careful management — if the period boundary is not handled correctly, tier resolution may use stale counts.

## Alternatives Considered

### In-Process Memory Cache (sync.Map or ristretto)

- **ALT-001**: **Description**: Cache tariff and lookup data in the Pricing Engine's process memory using `sync.Map` or a library like `ristretto`.
- **ALT-002**: **Rejection Reason**: In-process cache is not shared across multiple Pricing Engine instances. Horizontal scaling would require each instance to independently warm its cache, and cache invalidation from the Admin API would require broadcasting to all instances. Redis provides a shared, externally invalidatable cache.

### Memcached

- **ALT-003**: **Description**: Simple, high-performance distributed cache with a simpler data model than Redis.
- **ALT-004**: **Rejection Reason**: Memcached lacks atomic operations (`INCR` with TTL, `SETNX`), Hash type for lookup tables, and persistence options. Redis's richer data model is required for the idempotency and usage counter use cases.

### PostgreSQL with Connection Pooling (PgBouncer)

- **ALT-005**: **Description**: Use PgBouncer to pool connections and rely on PostgreSQL's buffer cache for hot data.
- **ALT-006**: **Rejection Reason**: Even with connection pooling, PostgreSQL query latency (5–20ms) is an order of magnitude higher than Redis (< 1ms). At 10,000 events/second, this would require 50–200 database connections just for tariff reads, saturating the pool.

## Implementation Notes

- **IMP-001**: The `CacheRepository` interface in `internal/domain/repository/` abstracts all Redis operations. The Pricing Engine never imports `go-redis` directly.
- **IMP-002**: On Admin API startup, a cache warm-up routine must pre-populate all active tariff and lookup keys from PostgreSQL.
- **IMP-003**: Redis must be configured with `maxmemory-policy allkeys-lru` to prevent OOM errors from evicting idempotency keys before their TTL expires. Alternatively, use a dedicated Redis instance for idempotency keys.
- **IMP-004**: Success criterion: 99% of tariff resolution cache hits, measured via `pricing_engine_cache_hits_total` / `pricing_engine_cache_misses_total` Prometheus metrics.

## References

- **REF-001**: [spec: 04-persistence/requirements.md — REQ-04: Redis Cache Contracts](./../.kiro/specs/04-persistence/requirements.md)
- **REF-002**: [spec: 03-pricing-engine/requirements.md — REQ-02, REQ-03, REQ-07](./../.kiro/specs/03-pricing-engine/requirements.md)
- **REF-003**: [spec: 04-persistence/design.md — Section 7: Redis Cache Design](./../.kiro/specs/04-persistence/design.md)
- **REF-004**: ADR-0004 — PostgreSQL as the Primary Relational Database
