package domain

import (
	"fmt"
	"math/big"
)

// Money represents an amount of money with high precision using big.Rat.
type Money struct {
	value *big.Rat
}

// NewMoney creates a new Money value object.
func NewMoney(numerator, denominator int64) *Money {
	return &Money{
		value: big.NewRat(numerator, denominator),
	}
}

// NewMoneyFromRat creates a new Money value object from a big.Rat.
func NewMoneyFromRat(r *big.Rat) *Money {
	return &Money{
		value: new(big.Rat).Set(r),
	}
}

// Value returns the underlying big.Rat.
func (m *Money) Value() *big.Rat {
	return new(big.Rat).Set(m.value)
}

// Numerator returns the numerator of the underlying rat.
func (m *Money) Numerator() int64 {
	return m.value.Num().Int64()
}

// Denominator returns the denominator of the underlying rat.
func (m *Money) Denominator() int64 {
	return m.value.Den().Int64()
}

// String returns a string representation of the money value.
func (m *Money) String() string {
	return m.value.FloatString(2)
}

// Mul multiplies the money by a ratio.
func (m *Money) Mul(rat *big.Rat) *Money {
	newValue := new(big.Rat).Mul(m.value, rat)
	return &Money{value: newValue}
}

// Sub subtracts another money value.
func (m *Money) Sub(other *Money) *Money {
	newValue := new(big.Rat).Sub(m.value, other.value)
	return &Money{value: newValue}
}

// Add adds another money value.
func (m *Money) Add(other *Money) *Money {
	newValue := new(big.Rat).Add(m.value, other.value)
	return &Money{value: newValue}
}

// Cmp compares two money values.
func (m *Money) Cmp(other *Money) int {
	return m.value.Cmp(other.value)
}

func (m *Money) IsZero() bool {
	return m.value.Sign() == 0
}

func (m *Money) IsNegative() bool {
	return m.value.Sign() < 0
}
