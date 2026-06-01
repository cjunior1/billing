# Requirements — Product & Pricing Catalog

## Overview

The Product Catalog is the administrative backbone of the platform. It manages the lifecycle of Products, Tariffs (pricing rules), Volume Tiers, and Lookup Tables. All data configured here is the source of truth that the Pricing Engine consumes (via Redis cache).

## Requirements

### REQ-01: Product Management

**User Story:** As an admin user, I want to create, update, and deactivate products so that I can control which services are subject to billing.

#### Acceptance Criteria

- [ ] Create a product with: `name` (required), `description` (optional), `external_code` (optional, unique)
- [ ] Update product name, description, and external_code
- [ ] Deactivate a product (soft delete — sets `status = inactive`)
- [ ] Reactivate a previously deactivated product
- [ ] List products with pagination and filtering by status
- [ ] Fetch a single product by ID
- [ ] A product cannot be deleted if it has active tariffs associated

### REQ-02: Tariff (Pricing Rule) Management

**User Story:** As an admin user, I want to define pricing rules for a product with temporal validity so that prices can change over time without losing history.

#### Acceptance Criteria

- [ ] Create a tariff associated with a product, with: `formula` (CEL string), `valid_from` (datetime), `valid_to` (datetime, optional), `description`
- [ ] `valid_from` must be before `valid_to` when both are provided
- [ ] A product can have multiple tariffs, but only one active tariff per point in time (no overlapping validity periods for the same product)
- [ ] Update a tariff's formula, validity dates, and description
- [ ] Deactivate a tariff
- [ ] List tariffs for a product, ordered by `valid_from` descending
- [ ] The system validates CEL formula syntax on save and rejects invalid expressions

### REQ-03: Volume Tier Management

**User Story:** As an admin user, I want to define volume-based price tiers for a tariff so that unit prices decrease as usage volume increases.

#### Acceptance Criteria

- [ ] Create one or more tiers for a tariff, each with: `min_qty`, `max_qty` (optional for the last tier), `unit_price`
- [ ] Tiers must be contiguous and non-overlapping (e.g., 0–100, 101–500, 501+)
- [ ] `min_qty` must be >= 0 and `max_qty` must be > `min_qty` when provided
- [ ] Update and delete individual tiers
- [ ] List all tiers for a tariff ordered by `min_qty`
- [ ] Tiers are accessible in CEL formulas via the `tier_rate` variable resolved at calculation time

### REQ-04: Lookup Table Management

**User Story:** As an admin user, I want to manage reference data tables so that formulas can reference dynamic values like interchange rates or tax percentages.

#### Acceptance Criteria

- [ ] Create a lookup table with: `name` (unique), `description`
- [ ] Add, update, and delete key-value entries within a lookup table
- [ ] List all lookup tables with pagination
- [ ] List all entries for a given lookup table
- [ ] Lookup entries are accessible in CEL formulas via `lookup.<table_name>.<key>` syntax
- [ ] Deleting a lookup entry that is referenced by an active formula must produce a warning (not a hard block in MVP)

### REQ-05: Cache Synchronization

**User Story:** As the system, I want product catalog changes to be reflected in the Redis cache so that the Pricing Engine always has up-to-date data without querying PostgreSQL.

#### Acceptance Criteria

- [ ] On any create/update/delete of a Product, Tariff, VolumeTier, or LookupEntry, the corresponding Redis cache key is invalidated or updated
- [ ] Cache keys follow a consistent naming convention: `product:{id}`, `tariff:{product_id}:active`, `lookup:{table_name}`
- [ ] Cache entries have a configurable TTL (default: 5 minutes) as a safety net
- [ ] A manual cache refresh endpoint exists for admin use: `POST /admin/cache/refresh`

### REQ-06: REST API for Catalog

**User Story:** As an admin UI or external integration, I want a REST API to manage the product catalog so that I can automate configuration.

#### Acceptance Criteria

- [ ] All CRUD operations are exposed via REST endpoints under `/api/v1/`
- [ ] Responses follow a consistent JSON envelope: `{ "data": ..., "error": null }` or `{ "data": null, "error": { "code": "...", "message": "..." } }`
- [ ] HTTP status codes are used correctly: 200, 201, 400, 404, 409, 422, 500
- [ ] All list endpoints support `page`, `page_size`, and relevant filter query parameters
- [ ] Input validation errors return 422 with a list of field-level error messages
