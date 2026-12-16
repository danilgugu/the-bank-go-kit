// Package money provides an exact money type: integer minor units paired with
// a currency code (see ADR-0005). It never uses floating point.
package money

import (
	"errors"
	"fmt"
	"math"
	"regexp"
)

var (
	ErrCurrencyMismatch = errors.New("money: currency mismatch")
	ErrOverflow         = errors.New("money: amount overflow")
	ErrInvalidCurrency  = errors.New("money: invalid currency code")
)

// Currency codes are 3-10 uppercase letters/digits. ISO 4217 codes (USD) fit,
// and so do future custom currency codes.
var currencyRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{2,9}$`)

// Currency is a currency code such as "USD".
type Currency string

// ParseCurrency validates a currency code.
func ParseCurrency(s string) (Currency, error) {
	if !currencyRe.MatchString(s) {
		return "", fmt.Errorf("%w: %q", ErrInvalidCurrency, s)
	}
	return Currency(s), nil
}

// Money is an amount in minor units (e.g. cents) of a currency.
type Money struct {
	Amount   int64
	Currency Currency
}

// New returns Money with the given minor-unit amount and currency.
func New(amount int64, c Currency) Money { return Money{Amount: amount, Currency: c} }

// Add returns m + o. Both must share a currency, and the result must not overflow.
func (m Money) Add(o Money) (Money, error) {
	if m.Currency != o.Currency {
		return Money{}, fmt.Errorf("%w: %s vs %s", ErrCurrencyMismatch, m.Currency, o.Currency)
	}
	if (o.Amount > 0 && m.Amount > math.MaxInt64-o.Amount) ||
		(o.Amount < 0 && m.Amount < math.MinInt64-o.Amount) {
		return Money{}, ErrOverflow
	}
	return Money{Amount: m.Amount + o.Amount, Currency: m.Currency}, nil
}

// Sub returns m - o. Both must share a currency, and the result must not overflow.
func (m Money) Sub(o Money) (Money, error) {
	if o.Amount == math.MinInt64 {
		return Money{}, ErrOverflow
	}
	return m.Add(o.Neg())
}

// Neg returns -m. Callers must not negate math.MinInt64 (Sub guards this).
func (m Money) Neg() Money { return Money{Amount: -m.Amount, Currency: m.Currency} }

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool { return m.Amount == 0 }

// IsNegative reports whether the amount is below zero.
func (m Money) IsNegative() bool { return m.Amount < 0 }

// String renders e.g. "1234 USD" (minor units). Use a currency-aware formatter for UI.
func (m Money) String() string { return fmt.Sprintf("%d %s", m.Amount, m.Currency) }
