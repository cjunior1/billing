# Requirements — Ingress Service

## Overview

The Ingress Service is the entry point for all usage events. It is designed to be extremely lightweight on the critical path: validate the event schema, assign a unique ID, and publish to NATS `events.raw` as fast as possible. It also handles batch file uploads for historical or bulk event processing.

## Requirements

### REQ-01: Real-Time Event Ingestion API

**User Story:** As an external system, I want to submit usage events via a REST API so that they are queued for pricing in near real-time.

#### Acceptance Criteria

- [ ] `POST /api/v1/events` accepts a JSON payload with the following fields:
  - `product_code` (string, required)
  - `merchant_id` (string, required)
  - `amount` (number, required, >= 0)
  - `occurred_at` (ISO 8601 datetime, required)
  - `metadata` (object, optional) — arbitrary key-value pairs for formula variables
- [ ] The endpoint validates the schema and returns `422` with field errors on invalid input
- [ ] On success, the service assigns a UUID (`event_id`) and publishes the event to NATS topic `events.raw`
- [ ] The endpoint returns `202 Accepted` with the assigned `event_id` — it does **not** wait for pricing to complete
- [ ] End-to-end latency from request receipt to NATS publish must be < 50ms under normal load
- [ ] The endpoint does **not** query PostgreSQL or Redis — schema validation only

### REQ-02: Event Schema Validation

**User Story:** As the system, I want to reject malformed events at the ingress boundary so that the Pricing Engine only processes well-formed data.

#### Acceptance Criteria

- [ ] `product_code` must be a non-empty string
- [ ] `merchant_id` must be a non-empty string
- [ ] `amount` must be a non-negative number
- [ ] `occurred_at` must be a valid ISO 8601 datetime and not in the future (tolerance: 60 seconds)
- [ ] `metadata` values must be strings, numbers, or booleans — no nested objects
- [ ] Validation errors are returned as a list: `[{ "field": "amount", "message": "must be >= 0" }]`

### REQ-03: Idempotency Key Support

**User Story:** As an external system, I want to submit the same event multiple times safely so that network retries do not cause duplicate processing.

#### Acceptance Criteria

- [ ] The API accepts an optional `Idempotency-Key` header (UUID format)
- [ ] If the same `Idempotency-Key` is received within a 24-hour window, the original `event_id` is returned without re-publishing to NATS
- [ ] Idempotency keys are stored in Redis with a 24-hour TTL
- [ ] If no `Idempotency-Key` is provided, the event is always published (caller is responsible for deduplication)

### REQ-04: Batch File Upload

**User Story:** As an admin user, I want to upload a CSV or JSONLines file of historical events so that I can process bulk data without calling the API per event.

#### Acceptance Criteria

- [ ] `POST /api/v1/events/batch` accepts a multipart file upload
- [ ] Supported formats: CSV (with header row) and JSONLines (one JSON object per line)
- [ ] CSV required columns: `product_code`, `merchant_id`, `amount`, `occurred_at`
- [ ] CSV optional columns: any additional columns are mapped to `metadata`
- [ ] The endpoint returns `202 Accepted` immediately with a `batch_id` — processing is asynchronous
- [ ] Each valid row is published as an individual event to NATS `events.raw`
- [ ] Invalid rows are collected and reported in the batch status response (not rejected wholesale)
- [ ] Maximum file size: 100MB
- [ ] Batch processing applies rate limiting: max 1,000 events/second published to NATS

### REQ-05: Batch Status Tracking

**User Story:** As an admin user, I want to check the status of a batch upload so that I know how many events were processed and how many failed.

#### Acceptance Criteria

- [ ] `GET /api/v1/events/batch/{batch_id}` returns:
  - `status`: `pending` | `processing` | `completed` | `failed`
  - `total_rows`: total rows in the file
  - `processed`: rows successfully published to NATS
  - `failed`: rows that failed validation
  - `errors`: list of `{ "row": N, "field": "...", "message": "..." }` (capped at 100 entries)
- [ ] Batch status is stored in Redis with a 48-hour TTL
- [ ] A completed batch with zero failures has `status: completed`
- [ ] A batch where all rows fail has `status: failed`

### REQ-06: NATS Event Envelope

**User Story:** As the Pricing Engine, I want events published to NATS to have a consistent envelope so that I can process them without ambiguity.

#### Acceptance Criteria

- [ ] Every message published to `events.raw` follows this JSON structure:
  ```json
  {
    "event_id": "uuid",
    "product_code": "string",
    "merchant_id": "string",
    "amount": 0.00,
    "occurred_at": "ISO8601",
    "ingested_at": "ISO8601",
    "metadata": {},
    "source": "api" | "batch",
    "batch_id": "uuid | null"
  }
  ```
- [ ] NATS JetStream is used with `AckExplicit` policy — messages are not lost if the consumer crashes
- [ ] The subject is `events.raw` and the stream is named `EVENTS`

### REQ-07: Health & Readiness Endpoints

**User Story:** As an operator, I want health check endpoints so that the service can be monitored and load-balanced correctly.

#### Acceptance Criteria

- [ ] `GET /health/live` returns `200 OK` if the process is running
- [ ] `GET /health/ready` returns `200 OK` only if NATS connection is healthy; returns `503` otherwise
- [ ] Both endpoints respond within 100ms
