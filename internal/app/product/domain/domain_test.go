package domain

import (
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMoney_Precision(t *testing.T) {
	// Test: 1/3 + 1/3 + 1/3 should be exactly 1
	m1 := NewMoney(1, 3)
	m2 := NewMoney(1, 3)
	m3 := NewMoney(1, 3)

	sum := m1.Add(m2).Add(m3)
	assert.Equal(t, "1.00", sum.String())
	assert.Equal(t, int64(1), sum.Numerator())
	assert.Equal(t, int64(1), sum.Denominator())

	// Test: Multiplying 100 by 10% discount
	price := NewMoney(100, 1)
	discountPct := big.NewRat(10, 100)
	reduction := price.Mul(discountPct)
	assert.Equal(t, "10.00", reduction.String())

	finalPrice := price.Sub(reduction)
	assert.Equal(t, "90.00", finalPrice.String())
}

func TestProduct_DiscountLifecycle(t *testing.T) {
	now := time.Now()
	p := NewProduct("1", "Laptop", "High end", "Tech", NewMoney(1000, 1), now)

	// Initial state
	assert.Equal(t, ProductStatusInactive, p.Status())
	assert.Equal(t, "1000.00", p.EffectivePrice(now).String())

	// Activate
	err := p.Activate(now)
	assert.NoError(t, err)
	assert.Equal(t, ProductStatusActive, p.Status())

	// Apply valid discount
	d, _ := NewDiscount(big.NewRat(20, 100), now.Add(-time.Hour), now.Add(time.Hour))
	err = p.ApplyDiscount(d, now)
	assert.NoError(t, err)
	assert.Equal(t, "800.00", p.EffectivePrice(now).String())

	// Expired discount should not apply
	futureNow := now.Add(2 * time.Hour)
	assert.Equal(t, "1000.00", p.EffectivePrice(futureNow).String())
}

func TestChangeTracker_Efficiency(t *testing.T) {
	now := time.Now()
	p := NewProduct("1", "Laptop", "High end", "Tech", NewMoney(1000, 1), now)
	p.Changes().Clear() // Mocking load from DB

	// Partial update
	_ = p.UpdateDetails("New Laptop", "High end", "Tech", now)

	assert.True(t, p.Changes().Dirty(FieldName))
	assert.False(t, p.Changes().Dirty(FieldDescription))
	assert.False(t, p.Changes().Dirty(FieldCategory))
	assert.Len(t, p.Changes().Fields(), 1)
}
