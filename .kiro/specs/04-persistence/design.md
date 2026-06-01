# Design — Persistence Layer & Database Migrations

## Overview

This document details the database schema, migration strategy, file structure, SQL scripts, indexes, and the repository pattern implementation. It covers both PostgreSQL (source of truth) and Redis (runtime cache).

---

## 1. Migration Strategy

### Tool: `golang-migrate`

All schema changes are managed via versioned SQL files using [`golang-migrate`](https://github.com/golang-migrate/migrate). Each migration has an `up` (apply) and `down` (rollback) file.

```mermaid
flowchart LR
    Dev["Developer\nwrites SQL"] --> File["db/migrations/\n000N_description.up.sql\n000N_description.down.sql"]
    File --> CI["CI Pipeline\nmake migrate"]
    CI --> PG[("PostgreSQL\nschema_migrations table")]
    PG --> App["Application\nstarts safely"]

    style Dev fill:#e8f5e9,stroke:#2e7d32
    style PG fill:#e3f2fd,stroke:#1565c0
    style App fill:#e8eaf6,stroke:#3949ab
```

### Naming Convention

```
db/migrations/
├── 000001_create_products.up.sql
├── 000001_create_products.down.sql
├── 000002_create_tariffs.up.sql
├── 000002_create_tariffs.down.sql
├── 000003_create_volume_tiers.up.sql
├── 000003_create_volume_tiers.down.sql
├── 000004_create_lookup_tables.up.sql
├── 000004_create_lookup_tables.down.sql
├── 000005_create_lookup_entries.up.sql
├── 000005_create_lookup_entries.down.sql
├── 000006_create_usage_events.up.sql
├── 000006_create_usage_events.down.sql
├── 000007_create_billed_events.up.sql
├── 000007_create_billed_events.down.sql
├── 000008_create_dlq_events.up.sql
├── 000008_create_dlq_events.down.sql
└── 000009_create_indexes.up.sql
    000009_create_indexes.down.sql
```

### Rules

- Never edit a migration that has already been applied to any environment
- Each migration must be independently reversible via its `.down.sql`
- Migrations run in a transaction — if any statement fails, the whole migration rolls back
- The `schema_migrations` table (managed by golang-migrate) tracks applied versions

---

## 2. Schema Overview

```mermaid
erDiagram
    products {
        uuid id PK
        varchar name
        text description
        varchar external_code UK
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }

    tariffs {
        uuid id PK
        uuid product_id FK
        text formula
        text description
        varchar status
        timestamptz valid_from
        timestamptz valid_to
        timestamptz created_at
        timestamptz updated_at
    }

    volume_tiers {
        uuid id PK
        uuid tariff_id FK
        numeric min_qty
        numeric max_qty
        numeric unit_price
        timestamptz created_at
    }

    lookup_tables {
        uuid id PK
        varchar name UK
        text description
        timestamptz created_at
        timestamptz updated_at
    }

    lookup_entries {
        uuid id PK
        uuid lookup_table_id FK
        varchar key
        text value
        timestamptz created_at
    }

    usage_events {
        uuid id PK
        varchar product_code
        varchar merchant_id
        numeric amount
        jsonb metadata
        varchar source
        uuid batch_id
        timestamptz occurred_at
        timestamptz ingested_at
    }

    billed_events {
        uuid id PK
        uuid usage_event_id FK
        uuid tariff_id FK
        text formula_used
        jsonb input_vars
        numeric result_amount
        timestamptz billed_at
    }

    dlq_events {
        uuid id PK
        uuid usage_event_id
        jsonb original_event
        varchar error_code
        text error_message
        int retry_count
        timestamptz failed_at
        timestamptz replayed_at
    }

    products ||--o{ tariffs : "has many"
    tariffs ||--o{ volume_tiers : "has many"
    lookup_tables ||--o{ lookup_entries : "has many"
    usage_events ||--o| billed_events : "produces one"
    usage_events ||--o| dlq_events : "may produce one"
    tariffs ||--o{ billed_events : "applied in"
```

---

## 3. Migration Files (SQL)

### Migration 000001 — products

```sql
-- 000001_create_products.up.sql
CREATE TABLE products (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    external_code VARCHAR(100) UNIQUE,
    status        VARCHAR(20)  NOT NULL DEFAULT 'active'
                               CHECK (status IN ('active', 'inactive')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
```

```sql
-- 000001_create_products.down.sql
DROP TABLE IF EXISTS products;
```

---

### Migration 000002 — tariffs

```sql
-- 000002_create_tariffs.up.sql
CREATE TABLE tariffs (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  UUID        NOT NULL REFERENCES products(id),
    formula     TEXT        NOT NULL,
    description TEXT,
    status      VARCHAR(20) NOT NULL DEFAULT 'active'
                            CHECK (status IN ('active', 'inactive')),
    valid_from  TIMESTAMPTZ NOT NULL,
    valid_to    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT tariffs_valid_range CHECK (valid_to IS NULL OR valid_to > valid_from)
);
```

```sql
-- 000002_create_tariffs.down.sql
DROP TABLE IF EXISTS tariffs;
```

---

### Migration 000003 — volume_tiers

```sql
-- 000003_create_volume_tiers.up.sql
CREATE TABLE volume_tiers (
    id         UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    tariff_id  UUID           NOT NULL REFERENCES tariffs(id) ON DELETE CASCADE,
    min_qty    NUMERIC(18,4)  NOT NULL CHECK (min_qty >= 0),
    max_qty    NUMERIC(18,4)  CHECK (max_qty IS NULL OR max_qty > min_qty),
    unit_price NUMERIC(18,6)  NOT NULL CHECK (unit_price >= 0),
    created_at TIMESTAMPTZ    NOT NULL DEFAULT now()
);
```

```sql
-- 000003_create_volume_tiers.down.sql
DROP TABLE IF EXISTS volume_tiers;
```

---

### Migration 000004 — lookup_tables

```sql
-- 000004_create_lookup_tables.up.sql
CREATE TABLE lookup_tables (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
```

```sql
-- 000004_create_lookup_tables.down.sql
DROP TABLE IF EXISTS lookup_tables;
```

---

### Migration 000005 — lookup_entries

```sql
-- 000005_create_lookup_entries.up.sql
CREATE TABLE lookup_entries (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    lookup_table_id UUID         NOT NULL REFERENCES lookup_tables(id) ON DELETE CASCADE,
    key             VARCHAR(255) NOT NULL,
    value           TEXT         NOT NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),

    UNIQUE (lookup_table_id, key)
);
```

```sql
-- 000005_create_lookup_entries.down.sql
DROP TABLE IF EXISTS lookup_entries;
```

---

### Migration 000006 — usage_events

```sql
-- 000006_create_usage_events.up.sql
CREATE TABLE usage_events (
    id           UUID           PRIMARY KEY,  -- assigned by Ingress, not DB
    product_code VARCHAR(100)   NOT NULL,
    merchant_id  VARCHAR(100)   NOT NULL,
    amount       NUMERIC(18,6)  NOT NULL CHECK (amount >= 0),
    metadata     JSONB,
    source       VARCHAR(20)    NOT NULL CHECK (source IN ('api', 'batch')),
    batch_id     UUID,
    occurred_at  TIMESTAMPTZ    NOT NULL,
    ingested_at  TIMESTAMPTZ    NOT NULL
);
```

```sql
-- 000006_create_usage_events.down.sql
DROP TABLE IF EXISTS usage_events;
```

> Note: `id` has no `DEFAULT` — it is always provided by the Ingress Service to guarantee the same UUID is used for idempotency checks.

---

### Migration 000007 — billed_events

```sql
-- 000007_create_billed_events.up.sql
CREATE TABLE billed_events (
    id             UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    usage_event_id UUID           NOT NULL REFERENCES usage_events(id),
    tariff_id      UUID           NOT NULL REFERENCES tariffs(id),
    formula_used   TEXT           NOT NULL,
    input_vars     JSONB,
    result_amount  NUMERIC(18,6)  NOT NULL,
    billed_at      TIMESTAMPTZ    NOT NULL DEFAULT now()
);
```

```sql
-- 000007_create_billed_events.down.sql
DROP TABLE IF EXISTS billed_events;
```

---

### Migration 000008 — dlq_events

```sql
-- 000008_create_dlq_events.up.sql
CREATE TABLE dlq_events (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    usage_event_id UUID,       -- nullable: event may have failed before ID was assigned
    original_event JSONB       NOT NULL,
    error_code     VARCHAR(100) NOT NULL,
    error_message  TEXT,
    retry_count    INT          NOT NULL DEFAULT 0,
    failed_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    replayed_at    TIMESTAMPTZ
);
```

```sql
-- 000008_create_dlq_events.down.sql
DROP TABLE IF EXISTS dlq_events;
```

---

### Migration 000009 — indexes

```sql
-- 000009_create_indexes.up.sql

-- products
CREATE INDEX idx_products_status
    ON products (status);

-- tariffs
CREATE INDEX idx_tariffs_product_status
    ON tariffs (product_id, status);

CREATE INDEX idx_tariffs_validity
    ON tariffs (valid_from, valid_to);

-- usage_events
CREATE INDEX idx_usage_events_merchant_product_date
    ON usage_events (merchant_id, product_code, occurred_at DESC);

-- billed_events
CREATE INDEX idx_billed_events_usage_event_id
    ON billed_events (usage_event_id);

CREATE INDEX idx_billed_events_merchant_product
    ON billed_events (tariff_id, billed_at DESC);

-- dlq_events
CREATE INDEX idx_dlq_events_error_code_failed_at
    ON dlq_events (error_code, failed_at DESC);

CREATE INDEX idx_dlq_events_usage_event_id
    ON dlq_events (usage_event_id)
    WHERE usage_event_id IS NOT NULL;
```

```sql
-- 000009_create_indexes.down.sql
DROP INDEX IF EXISTS idx_products_status;
DROP INDEX IF EXISTS idx_tariffs_product_status;
DROP INDEX IF EXISTS idx_tariffs_validity;
DROP INDEX IF EXISTS idx_usage_events_merchant_product_date;
DROP INDEX IF EXISTS idx_billed_events_usage_event_id;
DROP INDEX IF EXISTS idx_billed_events_merchant_product;
DROP INDEX IF EXISTS idx_dlq_events_error_code_failed_at;
DROP INDEX IF EXISTS idx_dlq_events_usage_event_id;
```

---

## 4. Migration Execution Flow

```mermaid
flowchart TD
    Start(["make migrate"]) --> Connect["Connect to PostgreSQL\nvia DATABASE_URL"]
    Connect -->|"connection failed"| Err1["Exit with error"]
    Connect -->|"ok"| Lock["Acquire advisory lock\n(prevents concurrent migrations)"]
    Lock --> Check["Read schema_migrations\nGet current version"]
    Check --> Pending{"Pending\nmigrations?"}
    Pending -->|"none"| Done(["Already up to date"])
    Pending -->|"yes"| TxBegin["BEGIN TRANSACTION"]
    TxBegin --> RunSQL["Execute .up.sql\nstatements"]
    RunSQL -->|"SQL error"| Rollback["ROLLBACK\nLog error + exit"]
    RunSQL -->|"ok"| Record["INSERT INTO schema_migrations\n(version, dirty=false)"]
    Record --> Commit["COMMIT"]
    Commit --> Next{"More pending\nmigrations?"}
    Next -->|"yes"| TxBegin
    Next -->|"no"| ReleaseLock["Release advisory lock"]
    ReleaseLock --> Done2(["Migration complete"])

    style Start fill:#e8f5e9,stroke:#2e7d32
    style Done fill:#e8f5e9,stroke:#2e7d32
    style Done2 fill:#e8f5e9,stroke:#2e7d32
    style Err1 fill:#ffebee,stroke:#c62828
    style Rollback fill:#ffebee,stroke:#c62828
```

---

## 5. Index Strategy

```mermaid
graph TD
    subgraph products_table["products"]
        P1["idx_products_status\nFILTER: status = 'active'"]
    end

    subgraph tariffs_table["tariffs"]
        T1["idx_tariffs_product_status\nFILTER: product_id + status\nUSE: find active tariff for product"]
        T2["idx_tariffs_validity\nFILTER: valid_from, valid_to\nUSE: temporal range queries"]
    end

    subgraph usage_events_table["usage_events"]
        U1["idx_usage_events_merchant_product_date\nFILTER: merchant_id + product_code\nORDER: occurred_at DESC\nUSE: volume aggregation per billing period"]
    end

    subgraph billed_events_table["billed_events"]
        B1["idx_billed_events_usage_event_id\nUSE: lookup result by source event"]
        B2["idx_billed_events_merchant_product\nFILTER: tariff_id + billed_at\nUSE: audit queries"]
    end

    subgraph dlq_events_table["dlq_events"]
        D1["idx_dlq_events_error_code_failed_at\nUSE: DLQ analysis by error type"]
        D2["idx_dlq_events_usage_event_id\nPARTIAL: WHERE usage_event_id IS NOT NULL\nUSE: find DLQ entry by event"]
    end

    style products_table fill:#e8f5e9,stroke:#2e7d32
    style tariffs_table fill:#e3f2fd,stroke:#1565c0
    style usage_events_table fill:#fff3e0,stroke:#e65100
    style billed_events_table fill:#e8eaf6,stroke:#3949ab
    style dlq_events_table fill:#ffebee,stroke:#c62828
```

---

## 6. Repository Pattern

### Dependency Flow

```mermaid
graph LR
    UC["Use Case\n(usecase/product)"]
    RI["ProductRepository\ninterface\n(domain/repository)"]
    IMPL["postgresProductRepo\nstruct\n(adapter/repository/postgres)"]
    PGX["pgx.Pool\n(infrastructure/postgres)"]

    UC -->|"depends on interface"| RI
    IMPL -->|"implements"| RI
    IMPL -->|"uses"| PGX
    UC -.->|"never knows about"| IMPL

    style RI fill:#e8eaf6,stroke:#3949ab
    style UC fill:#e8f5e9,stroke:#2e7d32
    style IMPL fill:#fff3e0,stroke:#e65100
    style PGX fill:#fce4ec,stroke:#c62828
```

### Error Translation at Repository Boundary

```mermaid
flowchart LR
    PGX_ERR["pgx error\ne.g. pgx.ErrNoRows\nor unique violation"]
    REPO["postgres repo\nTranslates to domain error"]
    DOMAIN_ERR["domain.ErrProductNotFound\nor domain.ErrOverlappingTariff"]
    UC["Use case\nreceives only domain errors"]

    PGX_ERR -->|"errors.Is check"| REPO
    REPO -->|"fmt.Errorf wrap"| DOMAIN_ERR
    DOMAIN_ERR --> UC

    style PGX_ERR fill:#ffebee,stroke:#c62828
    style DOMAIN_ERR fill:#fff3e0,stroke:#e65100
    style UC fill:#e8f5e9,stroke:#2e7d32
```

### Transaction Pattern (multi-table writes)

```mermaid
sequenceDiagram
    participant UC as Use Case
    participant Repo as TariffRepository
    participant PG as PostgreSQL

    UC->>Repo: CreateTariffWithTiers(ctx, tariff, tiers)
    Repo->>PG: BEGIN
    Repo->>PG: INSERT INTO tariffs ...
    PG-->>Repo: tariff_id
    Repo->>PG: INSERT INTO volume_tiers (batch)
    PG-->>Repo: ok
    Repo->>PG: COMMIT
    PG-->>Repo: ok
    Repo-->>UC: nil (success)

    Note over Repo,PG: On any error:
    Repo->>PG: ROLLBACK
    Repo-->>UC: wrapped domain error
```

---

## 7. Redis Cache Design

### Key Schema

```mermaid
graph TD
    subgraph Engine["Pricing Engine reads"]
        K1["tariff:{product_code}:active\nType: JSON string\nTTL: 5 min\nContent: Tariff + VolumeTiers"]
        K2["lookup:{table_name}\nType: Hash\nTTL: 5 min\nContent: key→value map"]
        K3["usage_count:{merchant}:{product}:{period}\nType: String (integer)\nTTL: end of billing period\nContent: event count for tier resolution"]
    end

    subgraph Ingress["Ingress Service reads/writes"]
        K4["idempotency:{idempotency-key}\nType: String\nTTL: 24h\nContent: event_id"]
        K5["batch:{batch_id}:status\nType: JSON string\nTTL: 48h\nContent: batch processing counters"]
    end

    subgraph Shared["Shared (Engine + Ingress)"]
        K6["processed:{event_id}\nType: String\nTTL: 72h\nContent: '1'\nPurpose: idempotency guard"]
    end

    subgraph Admin["Admin API writes (cache sync)"]
        K1
        K2
    end

    style Engine fill:#e3f2fd,stroke:#1565c0
    style Ingress fill:#e8f5e9,stroke:#2e7d32
    style Shared fill:#fff3e0,stroke:#e65100
    style Admin fill:#f3e5f5,stroke:#6a1b9a
```

### Cache Invalidation on Admin Writes

```mermaid
flowchart TD
    AdminWrite["Admin API write\n(create/update/delete)"] --> Entity{"Which entity?"}

    Entity -->|"Product"| P1["Invalidate:\ntariff:{product_code}:active"]
    Entity -->|"Tariff or VolumeTier"| T1["Rebuild:\ntariff:{product_code}:active\n(fetch from PG + SET in Redis)"]
    Entity -->|"LookupEntry"| L1["Rebuild:\nlookup:{table_name}\n(HSET all entries)"]

    P1 --> Done(["Cache updated"])
    T1 --> Done
    L1 --> Done

    style AdminWrite fill:#f3e5f5,stroke:#6a1b9a
    style Done fill:#e8f5e9,stroke:#2e7d32
```

---

## 8. Connection Pool Configuration

```mermaid
graph LR
    subgraph App["Application"]
        UC1["Use Case 1"]
        UC2["Use Case 2"]
        UC3["Use Case N"]
    end

    subgraph Pool["pgx.Pool"]
        C1["Conn 1"]
        C2["Conn 2"]
        C3["Conn 3"]
        CN["Conn N (max)"]
    end

    PG[("PostgreSQL\nmax_connections")]

    UC1 --> Pool
    UC2 --> Pool
    UC3 --> Pool
    Pool --> PG

    style Pool fill:#e3f2fd,stroke:#1565c0
    style PG fill:#e8eaf6,stroke:#3949ab
```

| Env Variable | Default | Description |
|---|---|---|
| `DB_MAX_OPEN_CONNS` | `25` | Max open connections in pool |
| `DB_MAX_IDLE_CONNS` | `5` | Max idle connections kept alive |
| `DB_CONN_MAX_LIFETIME` | `5m` | Max time a connection is reused |
| `DB_CONN_MAX_IDLE_TIME` | `1m` | Max time a connection sits idle |
| `DATABASE_URL` | required | Full DSN: `postgres://user:pass@host:5432/db` |

---

## 9. Migration Runbook

### First-time setup

```bash
# 1. Start PostgreSQL
make up

# 2. Run all migrations
make migrate

# 3. Verify
psql $DATABASE_URL -c "SELECT version, dirty FROM schema_migrations ORDER BY version;"
```

### Apply a new migration

```bash
# 1. Create the files (replace N with next version number)
touch db/migrations/000010_add_column_x.up.sql
touch db/migrations/000010_add_column_x.down.sql

# 2. Write the SQL, then apply
make migrate
```

### Rollback last migration

```bash
make migrate-down
```

### Check migration status

```bash
go run github.com/golang-migrate/migrate/v4/cmd/migrate \
  -path db/migrations \
  -database "$DATABASE_URL" version
```

### Force a version (use only to fix a dirty state)

```bash
go run github.com/golang-migrate/migrate/v4/cmd/migrate \
  -path db/migrations \
  -database "$DATABASE_URL" force <version>
```

> A migration is marked `dirty=true` when it fails mid-execution. Fix the SQL, then use `force` to reset the dirty flag before retrying.
