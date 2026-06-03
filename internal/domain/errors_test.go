package domain_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/cjunior1/billing/internal/domain"
	"github.com/stretchr/testify/assert"
)

// TestSentinelErrors_ErrorsIs verifies that every domain sentinel error can be
// detected with errors.Is after being wrapped with fmt.Errorf("context: %w", err).
func TestSentinelErrors_ErrorsIs(t *testing.T) {
	sentinels := []struct {
		name string
		err  error
	}{
		{"ErrProductNotFound", domain.ErrProductNotFound},
		{"ErrTariffNotFound", domain.ErrTariffNotFound},
		{"ErrUsageEventNotFound", domain.ErrUsageEventNotFound},
		{"ErrInvalidFormula", domain.ErrInvalidFormula},
		{"ErrOverlappingTariff", domain.ErrOverlappingTariff},
		{"ErrInvalidTierRange", domain.ErrInvalidTierRange},
		{"ErrNegativeAmount", domain.ErrNegativeAmount},
		{"ErrMissingCurrency", domain.ErrMissingCurrency},
		{"ErrNoActiveTariff", domain.ErrNoActiveTariff},
		{"ErrUnresolvedVariable", domain.ErrUnresolvedVariable},
		{"ErrFormulaEvaluation", domain.ErrFormulaEvaluation},
		{"ErrDuplicateEvent", domain.ErrDuplicateEvent},
		{"ErrCacheMiss", domain.ErrCacheMiss},
	}

	for _, tc := range sentinels {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := fmt.Errorf("context: %w", tc.err)
			assert.True(t, errors.Is(wrapped, tc.err),
				"errors.Is should return true for %s when wrapped with fmt.Errorf", tc.name)
		})
	}
}

// TestSentinelErrors_DoNotMatch verifies that different sentinel errors are distinct —
// wrapping one should not match another via errors.Is.
func TestSentinelErrors_DoNotMatch(t *testing.T) {
	wrapped := fmt.Errorf("context: %w", domain.ErrProductNotFound)
	assert.False(t, errors.Is(wrapped, domain.ErrTariffNotFound),
		"ErrProductNotFound wrapped should not match ErrTariffNotFound")
}

// TestSentinelErrors_ErrorMessages verifies the exact error message strings as
// specified in the design document.
func TestSentinelErrors_ErrorMessages(t *testing.T) {
	tests := []struct {
		err     error
		message string
	}{
		{domain.ErrProductNotFound, "product not found"},
		{domain.ErrTariffNotFound, "tariff not found"},
		{domain.ErrUsageEventNotFound, "usage event not found"},
		{domain.ErrInvalidFormula, "invalid CEL formula"},
		{domain.ErrOverlappingTariff, "tariff validity period overlaps with existing tariff"},
		{domain.ErrInvalidTierRange, "volume tier range is invalid or overlaps"},
		{domain.ErrNegativeAmount, "amount must be non-negative"},
		{domain.ErrMissingCurrency, "currency is required"},
		{domain.ErrNoActiveTariff, "no active tariff found for product"},
		{domain.ErrUnresolvedVariable, "formula references an unresolved variable"},
		{domain.ErrFormulaEvaluation, "formula evaluation failed"},
		{domain.ErrDuplicateEvent, "event already processed (idempotency)"},
		{domain.ErrCacheMiss, "cache miss"},
	}

	for _, tc := range tests {
		t.Run(tc.message, func(t *testing.T) {
			assert.Equal(t, tc.message, tc.err.Error())
		})
	}
}
