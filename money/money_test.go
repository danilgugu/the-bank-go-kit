package money

import (
	"errors"
	"math"
	"testing"
)

const usd Currency = "USD"

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Money
		want    Money
		wantErr error
	}{
		{"simple", New(100, usd), New(250, usd), New(350, usd), nil},
		{"negative", New(100, usd), New(-250, usd), New(-150, usd), nil},
		{"mismatch", New(1, usd), New(1, "EUR"), Money{}, ErrCurrencyMismatch},
		{"overflow", New(math.MaxInt64, usd), New(1, usd), Money{}, ErrOverflow},
		{"underflow", New(math.MinInt64, usd), New(-1, usd), Money{}, ErrOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Add(tt.b)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSub(t *testing.T) {
	got, err := New(500, usd).Sub(New(200, usd))
	if err != nil || got != New(300, usd) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := New(0, usd).Sub(New(math.MinInt64, usd)); !errors.Is(err, ErrOverflow) {
		t.Fatalf("expected overflow, got %v", err)
	}
}

func TestParseCurrency(t *testing.T) {
	for _, ok := range []string{"USD", "EUR", "MOON1"} {
		if _, err := ParseCurrency(ok); err != nil {
			t.Errorf("ParseCurrency(%q) unexpected error: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "us", "usd", "1USD", "TOOLONGCODE1"} {
		if _, err := ParseCurrency(bad); !errors.Is(err, ErrInvalidCurrency) {
			t.Errorf("ParseCurrency(%q) expected ErrInvalidCurrency, got %v", bad, err)
		}
	}
}

func TestPredicates(t *testing.T) {
	if !New(0, usd).IsZero() || New(1, usd).IsZero() {
		t.Error("IsZero")
	}
	if !New(-1, usd).IsNegative() || New(0, usd).IsNegative() {
		t.Error("IsNegative")
	}
	if s := New(1234, usd).String(); s != "1234 USD" {
		t.Errorf("String() = %q", s)
	}
}
