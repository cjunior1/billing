# Requirements — Persistence Layer

## Overview

Defines the database schema, migration strategy, repository implementations, and Redis cache contracts for the entire platform. This spec ensures that all services interact with storage through clean interfaces, keeping infrastructure details out of the domain and use case layers.

## Requirements

### REQ-01: Database Schema & Migrations

**User Story:** As a developer, I want a versioned migration system so that schema changes are reproducible and reversible across all environments.

#### Acceptance Criteria

- [ ] Migration tool: `golang-migrate` with SQL migration files
- [ ] Migration files live in `db/migrations/` and follow the naming convention: `{version}_{description}.up.sql` / `{version}_{description}.down.sql`
- [ ] `make migrate` runs all pending migrations against the configured database
- [ ] `make migrate-down` rolls back the last migration
- [ ] The following tables are created in the initial migration:

**`products`**
```sql
id          UUID PRIMARY KEY DEFAULT gen_random_uuid()
name        VARCHAR(255) NOT NULL
description TEXT
external_code VARCHAR(100) UNIQUE
status      VARCHAR(20) NOT NULL DEFAULT 'active'  -- active | inactive
created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
```

**`tariffs`**
```sql
id          UUID PRIMARY KEY DEFAULT gen_random_uuid()
product_id  UUID NOT NULL REFERENCES products(id)
formula     TEXT NOT NULL
description TEXT
valid_from  TIMESTAMPTZ NOT NULL
valid_to    TIMESTAMPTZ
status      VARCHAR(20) NOT NULL DEFAULT 'active'
created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
```

**`volume_tiers`**
```sql
id          UUID PRIMARY KEY DEFAULT gen_random_uuid()
tariff_id   UUID NOT NULL REFERENCES tariffs(id) ON DELETE CASCADE
min_qty     NUMERIC(18,4) NOT NULL
max_qty     NUMERIC(18,4)
unit_price  NUMERIC(18,6) NOT NULL
created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
```

**`lookup_tables`**
```sql
id          UUID PRIMARY KEY DEFAULT gen_random_uuid()
name        VARCHAR(100) NOT NULL UNIQUE
description TEXT
created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
```

**`lookup_entries`**
```sql
id               UUID PRIMARY KEY DEFAULT gen_random_uuid()
lookup_table_id  UUID NOT NULL REFERENCES lookup_tables(id) ON DELETE CASCADE
key              VARCHAR(255) NOT NULL
value            TEXT NOT NULL
created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
UNIQUE(lookup_table_id, key)
```

**`usage_events`**
```sql
id           UUID PRIMARY KEY
product_code VARCHAR(100) NOT NULL
merchant_id  VARCHAR(100) NOT NULL
amount       NUMERIC(18,6) NOT NULL
metadata     JSONB
occurred_at  TIMESTAMPTZ NOT NULL
ingested_at  TIMESTAMPTZ NOT NULL
source       VARCHAR(20) NOT NULL  -- api | batch
batch_id     UUID
```

**`billed_events`**
```sql
id              UUID PRIMARY KEY DEFAULT gen_random_uuid()
usage_event_id  UUID NOT NULL REFERENCES usage_events(id)
tariff_id       UUID NOT NULL REFERENCES tariffs(id)
formula_used    TEXT NOT NULL
input_vars      JSONB
result_amount   NUMERIC(18,6) NOT NULL
billed_at       TIMESTAMPTZ NOT NULL DEFAULT now()
```

**`dlq_events`**
```sql
id             UUID PRIMARY KEY DEFAULT gen_random_uuid()
usage_event_id UUID
original_event JSONB NOT NULL
error_code     VARCHAR(100) NOT NULL
error_message  TEXT
retry_count    INT NOT NULL DEFAULT 0
failed_at      TIMESTAMPTZ NOT NULL DEFAULT now()
replayed_at    TIMESTAMPTZ
```

### REQ-02: Repository Interfaces (Domain Layer)

**User Story:** As a developer, I want repository interfaces defined in the domain layer so that use cases are not coupled to any specific database technology.

#### Acceptance Criteria

- [ ] Each aggregate root has a corresponding repository interface in `internal/domain/`:
  - `ProductRepository` — `Create`, `Update`, `FindByID`, `FindByExternalCode`, `List`, `Delete`
  - `TariffRepository` — `Create`, `Update`, `FindByID`, `FindActiveByProductCode`, `ListByProduct`
  - `VolumeTierRepository` — `CreateBatch`, `FindByTariffID`, `DeleteByTariffID`
  - `LookupTableRepository` — `Create`, `Update`, `FindByID`, `FindByName`, `List`
  - `LookupEntryRepository` — `Upsert`, `FindByTableID`, `DeleteByKey`
  - `UsageEventRepository` — `Create`, `FindByID`
  - `BilledEventRepository` — `Create`, `FindByUsageEventID`
  - `DLQEventRepository` — `Create`, `FindByID`, `MarkReplayed`, `List`
- [ ] All repository methods accept `context.Context` as the first parameter
- [ ] Repository interfaces return domain errors, not database-specific errors

### REQ-03: PostgreSQL Repository Implementations

**User Story:** As a developer, I want PostgreSQL implementations of all repository interfaces so that data is persisted reliably.

#### Acceptance Criteria

- [ ] Implementations live in `internal/adapter/repository/postgres/`
- [ ] Use `pgx/v5` as the PostgreSQL driver (no ORM)
- [ ] All queries use parameterized statements — no string interpolation of user input
- [ ] Connection pool is configured via environment variables: `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`
- [ ] Database errors are wrapped and translated to domain errors at the repository boundary
- [ ] All write operations that span multiple tables use database transactions

### REQ-04: Redis Cache Contracts

**User Story:** As the Pricing Engine, I want a well-defined Redis key schema so that cache reads are predictable and consistent.

#### Acceptance Criteria

- [ ] Redis key schema:

| Key Pattern | Type | Content | TTL |
|---|---|---|---|
| `tariff:{product_code}:active` | JSON string | Serialized active `Tariff` + `VolumeTiers` | 5 min |
| `lookup:{table_name}` | Hash | `key → value` entries | 5 min |
| `processed:{event_id}` | String | `"1"` | 72 hours |
| `idempotency:{key}` | String | `event_id` | 24 hours |
| `batch:{batch_id}:status` | JSON string | Batch processing status | 48 hours |
| `usage_count:{merchant_id}:{product_code}:{period}` | String | Integer count | Until end of billing period |

- [ ] A `CacheRepository` interface is defined in `internal/domain/` with methods: `Get`, `Set`, `Delete`, `HGetAll`, `HSet`, `Incr`
- [ ] The Redis implementation lives in `internal/adapter/repository/redis/`
- [ ] Cache misses return a typed `ErrCacheMiss` sentinel error

### REQ-05: Database Indexes

**User Story:** As an operator, I want appropriate indexes on frequently queried columns so that query performance is acceptable under load.

#### Acceptance Criteria

- [ ] The following indexes are created in migrations:
  - `products(status)` — for filtering active products
  - `products(external_code)` — unique, for lookup by code
  - `tariffs(product_id, status)` — for finding active tariffs per product
  - `tariffs(valid_from, valid_to)` — for temporal range queries
  - `usage_events(merchant_id, product_code, occurred_at)` — for volume aggregation
  - `billed_events(usage_event_id)` — for lookup by source event
  - `dlq_events(error_code, failed_at)` — for DLQ analysis queries
