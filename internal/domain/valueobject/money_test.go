package valueobject_test

import (
	"errors"
	"testing"

	"github.com/cjunior1/billing/internal/domain/valueobject"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoney_ValidConstruction(t *testing.T) {
	tests := []struct {
		name     string
		amount   string
		currency string
	}{
		{"zero amount", "0", "BRL"},
		{"positive integer", "100", "USD"},
		{"positive decimal", "1.50", "BRL"},
		{"large amount", "999999.99", "EUR"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			amount, err := decimal.NewFromString(tc.amount)
			require.NoError(t, err)

			m, err := valueobject.NewMoney(amount, tc.currency)
			require.NoError(t, err)
			assert.Equal(t, amount, m.Amount())
			assert.Equal(t, tc.currency, m.Currency())
		})
	}
}

func TestNewMoney_NegativeAmountRejected(t *testing.T) {
	amount := decimal.NewFromFloat(-0.01)

	_, err := valueobject.NewMoney(amount, "BRL")

	require.Error(t, err)
	assert.True(t, errors.Is(err, valueobject.ErrNegativeAmount))
}

func TestNewMoney_EmptyCurrencyRejected(t *testing.T) {
	amount := decimal.NewFromInt(10)

	_, err := valueobject.NewMoney(amount, "")

	require.Error(t, err)
	assert.True(t, errors.Is(err, valueobject.ErrMissingCurrency))
}

func TestMoney_Add_MatchingCurrencies(t *testing.T) {
	a, err := valueobject.NewMoney(decimal.NewFromFloat(1.50), "BRL")
	require.NoError(t, err)

	b, err := valueobject.NewMoney(decimal.NewFromFloat(2.25), "BRL")
	require.NoError(t, err)

	result, err := a.Add(b)
	require.NoError(t, err)
	assert.Equal(t, decimal.NewFromFloat(3.75), result.Amount())
	assert.Equal(t, "BRL", result.Currency())
}

func TestMoney_Add_MismatchedCurrenciesReturnsError(t *testing.T) {
	a, err := valueobject.NewMoney(decimal.NewFromInt(10), "BRL")
	require.NoError(t, err)

	b, err := valueobject.NewMoney(decimal.NewFromInt(5), "USD")
	require.NoError(t, err)

	_, err = a.Add(b)
	require.Error(t, err)
	assert.True(t, errors.Is(err, valueobject.ErrCurrencyMismatch))
}

func TestMoney_String(t *testing.T) {
	tests := []struct {
		name     string
		amount   string
		currency string
		want     string
	}{
		{"simple decimal", "1.50", "BRL", "1.5 BRL"},
		{"integer amount", "100", "USD", "100 USD"},
		{"zero", "0", "EUR", "0 EUR"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			amount, err := decimal.NewFromString(tc.amount)
			require.NoError(t, err)

			m, err := valueobject.NewMoney(amount, tc.currency)
			require.NoError(t, err)
			assert.Equal(t, tc.want, m.String())
		})
	}
}
