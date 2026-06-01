# Requirements — Admin API & UI

## Overview

The Admin API exposes all management operations for the platform: product catalog CRUD, formula editor with CEL validation, lookup table management, DLQ inspection and replay, and cache management. The Admin UI consumes this API and provides a productive interface for operators.

## Requirements

### REQ-01: Admin API — Product Catalog Endpoints

**User Story:** As an admin user, I want REST endpoints to manage the full product catalog so that I can configure billing rules without direct database access.

#### Acceptance Criteria

**Products**
- [ ] `POST   /api/v1/products` — create product
- [ ] `GET    /api/v1/products` — list products (query params: `status`, `page`, `page_size`)
- [ ] `GET    /api/v1/products/{id}` — get product by ID
- [ ] `PUT    /api/v1/products/{id}` — update product
- [ ] `DELETE /api/v1/products/{id}` — deactivate product (soft delete)

**Tariffs**
- [ ] `POST   /api/v1/products/{product_id}/tariffs` — create tariff
- [ ] `GET    /api/v1/products/{product_id}/tariffs` — list tariffs for product
- [ ] `GET    /api/v1/tariffs/{id}` — get tariff by ID
- [ ] `PUT    /api/v1/tariffs/{id}` — update tariff
- [ ] `DELETE /api/v1/tariffs/{id}` — deactivate tariff

**Volume Tiers**
- [ ] `PUT    /api/v1/tariffs/{tariff_id}/tiers` — replace all tiers for a tariff (idempotent batch upsert)
- [ ] `GET    /api/v1/tariffs/{tariff_id}/tiers` — list tiers for a tariff

**Lookup Tables**
- [ ] `POST   /api/v1/lookups` — create lookup table
- [ ] `GET    /api/v1/lookups` — list lookup tables
- [ ] `GET    /api/v1/lookups/{id}` — get lookup table with entries
- [ ] `PUT    /api/v1/lookups/{id}` — update lookup table metadata
- [ ] `DELETE /api/v1/lookups/{id}` — delete lookup table
- [ ] `PUT    /api/v1/lookups/{id}/entries` — replace all entries (idempotent batch upsert)
- [ ] `GET    /api/v1/lookups/{id}/entries` — list entries

### REQ-02: CEL Formula Validation Endpoint

**User Story:** As an admin user, I want to validate a CEL formula before saving it so that I get immediate feedback on syntax errors.

#### Acceptance Criteria

- [ ] `POST /api/v1/formulas/validate` accepts:
  ```json
  { "formula": "CEL expression string" }
  ```
- [ ] Returns `200 OK` with `{ "valid": true }` for syntactically correct formulas
- [ ] Returns `200 OK` with `{ "valid": false, "error": "description" }` for invalid formulas
- [ ] Validation checks: CEL syntax, type compatibility, and that referenced variables follow the naming convention (`event.*`, `lookup.*.*`, `tier_rate`)
- [ ] Response time < 50ms

### REQ-03: DLQ Management Endpoints

**User Story:** As an operator, I want to inspect and replay failed events from the DLQ so that I can recover from pricing errors without data loss.

#### Acceptance Criteria

- [ ] `GET  /api/v1/dlq` — list DLQ events (query params: `error_code`, `from`, `to`, `page`, `page_size`)
- [ ] `GET  /api/v1/dlq/{id}` — get a single DLQ event with full original payload
- [ ] `POST /api/v1/dlq/{id}/replay` — re-publish the original event to `events.raw`
  - Returns `202 Accepted` on success
  - Increments `retry_count` on the DLQ record
  - Sets `replayed_at` timestamp
- [ ] `POST /api/v1/dlq/replay-batch` — replay multiple DLQ events by IDs (max 100 per request)
- [ ] Replayed events carry the original `event_id` so idempotency guards prevent double billing

### REQ-04: Cache Management Endpoints

**User Story:** As an operator, I want to manually trigger cache refresh so that I can force the Pricing Engine to pick up catalog changes immediately.

#### Acceptance Criteria

- [ ] `POST /api/v1/admin/cache/refresh` — invalidates and rebuilds all cache keys from PostgreSQL
  - Returns `202 Accepted` — refresh is asynchronous
- [ ] `POST /api/v1/admin/cache/refresh/product/{product_code}` — refreshes cache for a single product
  - Returns `200 OK` synchronously after refresh completes
- [ ] `GET  /api/v1/admin/cache/stats` — returns Redis key counts and memory usage for platform keys

### REQ-05: Billed Events Query Endpoints

**User Story:** As an admin user, I want to query billed events so that I can audit pricing results and investigate discrepancies.

#### Acceptance Criteria

- [ ] `GET /api/v1/billed-events` — list billed events (query params: `merchant_id`, `product_code`, `from`, `to`, `page`, `page_size`)
- [ ] `GET /api/v1/billed-events/{id}` — get a single billed event with full detail (formula used, input vars, tier applied)
- [ ] `GET /api/v1/billed-events/by-usage/{usage_event_id}` — get billed event by source usage event ID

### REQ-06: API Response Conventions

**User Story:** As a consumer of the Admin API, I want consistent response shapes so that I can build reliable integrations.

#### Acceptance Criteria

- [ ] All responses use the envelope:
  ```json
  {
    "data": <payload or null>,
    "error": null | { "code": "SNAKE_CASE_CODE", "message": "human readable", "details": [] }
  }
  ```
- [ ] Paginated list responses include:
  ```json
  {
    "data": { "items": [], "total": 0, "page": 1, "page_size": 20 },
    "error": null
  }
  ```
- [ ] HTTP status codes: `200` (success), `201` (created), `202` (accepted async), `400` (bad request), `404` (not found), `409` (conflict), `422` (validation error), `500` (internal error)
- [ ] All timestamps in responses are ISO 8601 UTC

### REQ-07: Admin UI — Core Screens (MVP)

**User Story:** As an admin user, I want a web interface to manage the platform so that I don't need to use the API directly.

#### Acceptance Criteria

- [ ] **Products screen** — list, create, edit, deactivate products
- [ ] **Tariff editor screen** — list tariffs for a product; create/edit tariff with:
  - CEL formula input using `monaco-editor` with syntax highlighting
  - Inline formula validation (calls `POST /api/v1/formulas/validate` on blur)
  - Volume tier table editor (add/remove/edit rows)
  - Validity date range picker
- [ ] **Lookup tables screen** — list tables; create/edit table with key-value entry editor
- [ ] **DLQ screen** — list failed events with filters; view event detail; replay single or batch
- [ ] **Billed events screen** — searchable list with merchant/product/date filters; detail view
- [ ] UI is built with React + TypeScript
- [ ] No visual block-based formula builder — text editor only in MVP
