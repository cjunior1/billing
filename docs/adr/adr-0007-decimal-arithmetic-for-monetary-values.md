---
title: "ADR-0007: Decimal Arithmetic for Monetary Values"
status: "Accepted"
date: "2026-06-01"
authors: "Platform Engineering Team"
tags: ["financial", "arithmetic", "decimal", "money", "precision"]
supersedes: ""
superseded_by: ""
---

# ADR-0007: Decimal Arithmetic for Monetary Values

## Status

Accepted

## Context

The platform calculates billing charges from user-defined CEL formulas operating on monetary amounts (e.g., `event.amount * tier_rate + lookup.fixed_fee`). These calculations involve:

- Multiplying transaction amounts by rates (e.g., `1234.56 * 0.0175`)
- Adding fixed fees to percentage-based charges
- Comparing amounts against tier thresholds
- Storing results in PostgreSQL with `NUMERIC(18,6)` precision

Go's native `float64` type uses IEEE 754 binary floating-point arithmetic, which cannot represent most decimal fractions exactly. For example:

```go
fmt.Println(0.1 + 0.2) // outputs: 0.30000000000000004
```

In a billing system, floating-point rounding errors accumulate across millions of events and can result in incorrect charges — a critical correctness failure.

## Decision

All monetary values and pricing calculations use **`github.com/shopspring/decimal`** (`decimal.Decimal` type). `float64` is never used for amounts, prices, tier thresholds, or formula results. The `Money` value object wraps `decimal.Decimal` with currency and non-negativity validation.

PostgreSQL stores monetary values as `NUMERIC(18,6)` (18 significant digits, 6 decimal places). CEL formula results are returned as `double` (float64) from the CEL evaluator and immediately converted to `decimal.Decimal` before storage and comparison.

## Consequences

### Positive

- **POS-001**: `decimal.Decimal` uses base-10 arithmetic, eliminating the rounding errors inherent in IEEE 754 binary floating-point. `0.1 + 0.2 == 0.3` is true.
- **POS-002**: `shopspring/decimal` supports all required operations: addition, subtraction, multiplication, division with configurable precision, comparison, and string formatting.
- **POS-003**: PostgreSQL `NUMERIC(18,6)` stores exact decimal values without rounding, consistent with the application-layer `decimal.Decimal` representation.
- **POS-004**: The `Money` value object enforces non-negativity and currency presence at construction time, preventing invalid monetary values from entering the domain.

### Negative

- **NEG-001**: `decimal.Decimal` operations are slower than `float64` arithmetic (heap allocation per operation). At 10,000 events/second, this adds measurable overhead. Benchmarking is required to confirm it stays within the latency budget.
- **NEG-002**: CEL's native numeric type is `double` (float64). Formula results must be converted from `float64` to `decimal.Decimal` after evaluation, introducing a potential precision loss at the boundary. The conversion must use string-based parsing (`decimal.NewFromString(strconv.FormatFloat(result, 'f', -1, 64))`) rather than `decimal.NewFromFloat` to minimize error.
- **NEG-003**: Adds a dependency (`shopspring/decimal`) to the domain layer. However, since `decimal.Decimal` is a pure-Go library with no external dependencies, this is acceptable.

## Alternatives Considered

### Native float64

- **ALT-001**: **Description**: Use Go's built-in `float64` for all monetary calculations. Simple, fast, no dependencies.
- **ALT-002**: **Rejection Reason**: IEEE 754 binary floating-point cannot represent most decimal fractions exactly. Rounding errors accumulate across millions of billing events, producing incorrect charges. Unacceptable for a financial system.

### Integer Arithmetic (amounts in cents)

- **ALT-003**: **Description**: Store all amounts as integers in the smallest currency unit (e.g., centavos). Perform all arithmetic in integer space.
- **ALT-004**: **Rejection Reason**: Percentage-based rates (e.g., `0.0175`) cannot be represented as integers without a fixed scaling factor. The scaling factor must be agreed upon across all formula authors, which is error-prone and limits formula expressiveness. `decimal.Decimal` handles this transparently.

### math/big.Rat (Go stdlib)

- **ALT-005**: **Description**: Go's standard library `math/big.Rat` provides arbitrary-precision rational arithmetic.
- **ALT-006**: **Rejection Reason**: `big.Rat` uses rational (fraction) arithmetic, not decimal. It does not map naturally to `NUMERIC(18,6)` in PostgreSQL. `shopspring/decimal` is purpose-built for financial decimal arithmetic and has a more ergonomic API.

## Implementation Notes

- **IMP-001**: The `Money` value object in `internal/domain/valueobject/money.go` wraps `decimal.Decimal` and enforces: `amount >= 0` and `currency != ""`. All monetary domain operations go through this type.
- **IMP-002**: CEL formula results (float64) are converted to `decimal.Decimal` using `decimal.NewFromString(strconv.FormatFloat(result, 'f', 10, 64))` — 10 decimal places of precision before rounding to `NUMERIC(18,6)`.
- **IMP-003**: PostgreSQL `NUMERIC(18,6)` columns are scanned into `decimal.Decimal` using `pgx`'s custom type scanner. A `pgtype` codec must be registered for `decimal.Decimal` in the connection pool setup.
- **IMP-004**: Success criterion: billing calculation results match expected values to 6 decimal places in all unit tests, with no floating-point rounding errors.

## References

- **REF-001**: [spec: 00-project-foundation/design.md — Value Objects: Money](./../.kiro/specs/00-project-foundation/design.md)
- **REF-002**: [shopspring/decimal Documentation](https://pkg.go.dev/github.com/shopspring/decimal)
- **REF-003**: [IEEE 754 Floating-Point Issues in Financial Systems](https://docs.oracle.com/cd/E19957-01/806-3568/ncg_goldberg.html)
- **REF-004**: ADR-0006 — CEL as the Formula Engine
