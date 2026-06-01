---
title: "ADR-0006: CEL (Common Expression Language) as the Formula Engine"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["formula-engine", "cel", "security", "sandbox", "pricing"]
supersedes: ""
superseded_by: ""
---

# ADR-0006: CEL (Common Expression Language) as the Formula Engine

## Status

Accepted

## Context

The platform requires a dynamic formula engine that allows admin users to define pricing rules as expressions (e.g., `(event.amount * tier_rate) + lookup.fixed_fee`). These formulas are stored as strings in PostgreSQL and evaluated at runtime for every usage event.

Key requirements for the formula engine:

- **Safety**: formulas are user-provided strings. The engine must not allow arbitrary code execution, file I/O, network calls, or infinite loops that could crash the Pricing Engine worker.
- **Determinism**: the same formula with the same inputs must always produce the same output. No side effects.
- **Performance**: formula evaluation must complete in < 100ms. CEL programs should be compiled once and cached, not recompiled per event.
- **Expressiveness**: support arithmetic operators, comparison operators, conditional expressions (`?:`), string functions, and variable references (`event.*`, `lookup.*.*`, `tier_rate`).
- **Type safety**: the engine must validate formula syntax and type compatibility before storing, providing immediate feedback to admin users.

## Decision

**CEL (Common Expression Language)** is the formula engine, implemented via the `google.golang.org/cel-go v0.20.1` library. CEL programs are compiled once at startup (or on cache refresh) and stored as compiled `cel.Program` objects in memory. Variable context is assembled per event from the event payload, volume tier resolution, and lookup table values.

Formula evaluation has a 100ms timeout enforced via Go context cancellation.

## Consequences

### Positive

- **POS-001**: CEL is a sandboxed expression language — it has no I/O, no network access, no side effects, and no ability to define functions or loops. A malicious formula cannot crash or compromise the Pricing Engine.
- **POS-002**: CEL evaluation is deterministic and runs in O(expression size) time and O(expression size) memory, providing predictable resource consumption per event.
- **POS-003**: CEL programs are compiled once and cached in memory. Per-event evaluation is pure interpretation of the compiled AST, avoiding repeated parsing overhead.
- **POS-004**: CEL is maintained by Google and used in production systems (Kubernetes admission webhooks, Firebase Security Rules). It is well-tested and actively maintained.
- **POS-005**: The `cel-go` library provides a type-checker that validates formula syntax and type compatibility at save time, enabling the `POST /api/v1/formulas/validate` endpoint to give immediate feedback.

### Negative

- **NEG-001**: CEL's expression language is limited by design — it cannot express complex multi-step algorithms (e.g., iterative tier calculations). Complex pricing logic must be decomposed into pre-resolved variables (`tier_rate`) before formula evaluation.
- **NEG-002**: CEL error messages can be cryptic for non-technical admin users. The Admin UI must translate CEL errors into user-friendly messages.
- **NEG-003**: The CEL environment must be carefully configured to expose only the intended variables (`event.*`, `lookup.*.*`, `tier_rate`). Misconfiguration could expose internal variables or allow type confusion.

## Alternatives Considered

### Lua (via gopher-lua)

- **ALT-001**: **Description**: Lua is a lightweight scripting language commonly embedded in applications (Nginx, Redis, game engines). `gopher-lua` provides a pure-Go Lua interpreter.
- **ALT-002**: **Rejection Reason**: Lua is a full programming language — it supports loops, file I/O (unless explicitly disabled), and arbitrary function definitions. Sandboxing Lua requires careful configuration and is error-prone. CEL's sandbox is guaranteed by design.

### JavaScript (via goja / otto)

- **ALT-003**: **Description**: JavaScript engines (`goja`, `otto`) allow embedding JS evaluation in Go. Familiar syntax for admin users.
- **ALT-004**: **Rejection Reason**: JavaScript is a full Turing-complete language. Sandboxing it to prevent infinite loops, I/O, and prototype pollution is complex and fragile. Performance is also lower than CEL for simple arithmetic expressions.

### Custom Expression Parser

- **ALT-005**: **Description**: Build a custom parser and evaluator for a domain-specific expression language.
- **ALT-006**: **Rejection Reason**: Significant development effort with no advantage over CEL. CEL already provides the exact feature set needed (arithmetic, comparisons, conditionals, type checking) with a production-grade implementation.

## Implementation Notes

- **IMP-001**: The CEL environment is initialized once in `pkg/cel/` with a fixed set of declared variables: `event` (map), `tier_rate` (double), `lookup` (map of maps). No additional variables are exposed.
- **IMP-002**: Compiled `cel.Program` objects are stored in a `sync.Map` keyed by tariff ID. On cache refresh (tariff update), the compiled program is evicted and recompiled on next use.
- **IMP-003**: Formula evaluation is wrapped in a goroutine with a 100ms context deadline. If the deadline is exceeded, the event is routed to DLQ with error code `FORMULA_TIMEOUT`.
- **IMP-004**: The `POST /api/v1/formulas/validate` endpoint must validate: (1) CEL syntax, (2) type compatibility (result must be numeric), (3) variable naming convention (`event.*`, `lookup.*.*`, `tier_rate` only).
- **IMP-005**: Success criterion: zero formula evaluation panics in production; all formula errors result in DLQ routing with a descriptive `error_message`.

## References

- **REF-001**: [spec: 03-pricing-engine/requirements.md — REQ-04: CEL Formula Execution](./../.kiro/specs/03-pricing-engine/requirements.md)
- **REF-002**: [spec: 05-admin-api/requirements.md — REQ-02: CEL Formula Validation Endpoint](./../.kiro/specs/05-admin-api/requirements.md)
- **REF-003**: [CEL Specification](https://github.com/google/cel-spec)
- **REF-004**: [cel-go Documentation](https://pkg.go.dev/google.golang.org/cel-go)
- **REF-005**: PRD RNF-05 — Segurança de Execução (Sandbox)
