// Package domain defines all sentinel errors for the billing domain.
// All layers (use cases, adapters, infrastructure) should import errors from here
// to enable consistent error identification with errors.Is.
package domain

import "errors"

// Entity lookup errors.
var (
	// ErrProductNotFound is returned when a requested product does not exist.
	ErrProductNotFound = errors.New("product not found")

	// ErrTariffNotFound is returned when a requested tariff does not exist.
	ErrTariffNotFound = errors.New("tariff not found")

	// ErrUsageEventNotFound is returned when a requested usage event does not exist.
	ErrUsageEventNotFound = errors.New("usage event not found")
)

// Validation and business rule errors.
var (
	// ErrInvalidFormula is returned when a CEL formula string fails validation.
	ErrInvalidFormula = errors.New("invalid CEL formula")

	// ErrOverlappingTariff is returned when a new tariff's validity period conflicts
	// with an existing tariff for the same product.
	ErrOverlappingTariff = errors.New("tariff validity period overlaps with existing tariff")

	// ErrInvalidTierRange is returned when a volume tier's range is invalid or overlaps
	// with another tier in the same tariff.
	ErrInvalidTierRange = errors.New("volume tier range is invalid or overlaps")

	// ErrNegativeAmount is returned when a monetary amount is negative.
	ErrNegativeAmount = errors.New("amount must be non-negative")

	// ErrMissingCurrency is returned when a monetary value has no currency code.
	ErrMissingCurrency = errors.New("currency is required")
)

// Runtime processing errors.
var (
	// ErrNoActiveTariff is returned when no active tariff is found for a given product.
	ErrNoActiveTariff = errors.New("no active tariff found for product")

	// ErrUnresolvedVariable is returned when a CEL formula references a variable
	// that could not be resolved from the event or lookup tables.
	ErrUnresolvedVariable = errors.New("formula references an unresolved variable")

	// ErrFormulaEvaluation is returned when CEL formula execution fails.
	ErrFormulaEvaluation = errors.New("formula evaluation failed")

	// ErrDuplicateEvent is returned when an event with the same ID has already been processed.
	ErrDuplicateEvent = errors.New("event already processed (idempotency)")
)

// Cache errors.
var (
	// ErrCacheMiss is returned when a key is not found in the cache.
	ErrCacheMiss = errors.New("cache miss")
)
