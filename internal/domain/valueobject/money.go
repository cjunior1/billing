// Package valueobject defines immutable value types for the billing domain.
package valueobject

import (
	"errors"
	"fmt"

	"github.com/cjunior1/billing/internal/domain"
	"github.com/shopspring/decimal"
)

// ErrNegativeAmount re-exports the canonical domain error for backward compatibility.
// Use domain.ErrNegativeAmount directly when importing from outside this package.
var ErrNegativeAmount = domain.ErrNegativeAmount

// ErrMissingCurrency re-exports the canonical domain error for backward compatibility.
// Use domain.ErrMissingCurrency directly when importing from outside this package.
var ErrMissingCurrency = domain.ErrMissingCurrency

// ErrCurrencyMismatch is returned when two Money values with different currencies are combined.
var ErrCurrencyMismatch = errors.New("currency mismatch")

// Money represents a monetary amount tied to a specific currency.
// It is immutable — all fields are unexported and only accessible via methods.
type Money struct {
	amount   decimal.Decimal
	currency string
}

// NewMoney creates a new Money value object.
// It returns ErrNegativeAmount if amount is negative and ErrMissingCurrency if currency is empty.
func NewMoney(amount decimal.Decimal, currency string) (Money, error) {
	if amount.IsNegative() {
		return Money{}, ErrNegativeAmount
	}
	if currency == "" {
		return Money{}, ErrMissingCurrency
	}
	return Money{amount: amount, currency: currency}, nil
}

// Amount returns the monetary amount.
func (m Money) Amount() decimal.Decimal {
	return m.amount
}

// Currency returns the ISO 4217 currency code.
func (m Money) Currency() string {
	return m.currency
}

// Add returns a new Money representing the sum of m and other.
// It returns ErrCurrencyMismatch if the two values have different currencies.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, fmt.Errorf("%w: %s vs %s", ErrCurrencyMismatch, m.currency, other.currency)
	}
	return Money{amount: m.amount.Add(other.amount), currency: m.currency}, nil
}

// String returns a human-readable representation in the form "<amount> <currency>".
// Example: "1.50 BRL"
func (m Money) String() string {
	return fmt.Sprintf("%s %s", m.amount.String(), m.currency)
}
