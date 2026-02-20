package domain

import (
	"math/big"
	"time"
)

// Discount represents a percentage-based price reduction.
type Discount struct {
	percentage *big.Rat
	startDate  time.Time
	endDate    time.Time
}

// NewDiscount creates a new Discount value object.
func NewDiscount(percentage *big.Rat, start, end time.Time) (*Discount, error) {
	if percentage.Cmp(big.NewRat(0, 1)) < 0 || percentage.Cmp(big.NewRat(1, 1)) > 0 {
		return nil, ErrInvalidDiscountPercentage
	}
	if end.Before(start) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percentage: new(big.Rat).Set(percentage),
		startDate:  start,
		endDate:    end,
	}, nil
}

// Percentage returns the discount percentage.
func (d *Discount) Percentage() *big.Rat {
	return new(big.Rat).Set(d.percentage)
}

// StartDate returns the start of the discount period.
func (d *Discount) StartDate() time.Time {
	return d.startDate
}

// EndDate returns the end of the discount period.
func (d *Discount) EndDate() time.Time {
	return d.endDate
}

// IsValidAt checks if the discount is active at the given time.
func (d *Discount) IsValidAt(now time.Time) bool {
	return (now.After(d.startDate) || now.Equal(d.startDate)) && (now.Before(d.endDate) || now.Equal(d.endDate))
}
