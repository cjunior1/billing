# Specs — Plataforma de Tarifação (MVP)

This directory contains the development specs for the billing/pricing platform. Each spec maps to a bounded context or infrastructure concern and is designed to be implemented in order, as later specs depend on earlier ones.

## Spec Index

| # | Spec | Description | Status |
|---|------|-------------|--------|
| 00 | [Project Foundation](./00-project-foundation/requirements.md) | Go module layout, Clean Architecture skeleton, config, logging, shared domain entities, Docker/Makefile | 🔲 Pending |
| 01 | [Product Catalog](./01-product-catalog/requirements.md) | Products, Tariffs, Volume Tiers, Lookup Tables CRUD + cache sync | 🔲 Pending |
| 02 | [Ingress Service](./02-ingress-service/requirements.md) | Real-time event API, batch upload, NATS publishing, idempotency | 🔲 Pending |
| 03 | [Pricing Engine](./03-pricing-engine/requirements.md) | NATS consumer, CEL formula execution, DLQ, idempotency guard, metrics | 🔲 Pending |
| 04 | [Persistence Layer](./04-persistence/requirements.md) | DB schema, migrations, repository interfaces & implementations, Redis contracts | 🔲 Pending |
| 05 | [Admin API & UI](./05-admin-api/requirements.md) | REST API for all management operations, DLQ replay, React admin UI | 🔲 Pending |

## Architecture Summary

```
cmd/
├── ingress/        → Ingress Service (spec 02)
├── engine/         → Pricing Engine (spec 03)
└── admin/          → Admin API (spec 05)

internal/
├── domain/         → Entities, repository interfaces (spec 00 + 04)
├── usecase/        → Business logic / use case interactors (spec 01–05)
├── adapter/
│   ├── http/       → HTTP handlers (spec 02, 05)
│   ├── nats/       → NATS publishers & subscribers (spec 02, 03)
│   └── repository/
│       ├── postgres/  → PostgreSQL implementations (spec 04)
│       └── redis/     → Redis implementations (spec 04)
└── infrastructure/ → Server bootstrap, DI wiring (spec 00)

pkg/
└── cel/            → CEL environment & formula compiler (spec 03)

db/
└── migrations/     → SQL migration files (spec 04)
```

## Implementation Order

Implement specs in numerical order. Each spec's acceptance criteria are the definition of done for that phase.

1. **00 → 04** first: foundation + persistence gives you the data layer all services need
2. **01** next: product catalog populates the data that the engine depends on
3. **02 + 03** in parallel: ingress and engine are independent services that share only the NATS contract
4. **05** last: admin API wraps use cases already implemented in spec 01
