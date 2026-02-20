package domain

import "errors"

var (
	ErrInvalidDiscountPercentage = errors.New("invalid discount percentage: must be between 0 and 1")
	ErrInvalidDiscountPeriod     = errors.New("invalid discount period: end date must be after start date")
	ErrProductNotActive          = errors.New("product is not active")
	ErrProductArchived           = errors.New("product is archived")
	ErrProductNotFound           = errors.New("product not found")
)
