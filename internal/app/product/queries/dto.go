package queries

import (
	"math/big"
	"time"
)

type ProductDTO struct {
	ID             string
	Name           string
	Description    string
	Category       string
	BasePrice      PriceDTO
	EffectivePrice PriceDTO
	Discount       *DiscountDTO
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ArchivedAt     *time.Time
}

type PriceDTO struct {
	Numerator   int64
	Denominator int64
	String      string
}

type DiscountDTO struct {
	Percentage *big.Rat
	StartDate  time.Time
	EndDate    time.Time
}
