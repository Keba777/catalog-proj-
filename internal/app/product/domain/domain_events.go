package domain

import (
	"math/big"
	"time"
)

// DomainEvent is a simple marker interface for domain events.
type DomainEvent interface {
	OccurredAt() time.Time
}

type ProductCreatedEvent struct {
	ProductID string
	At        time.Time
}

func (e *ProductCreatedEvent) OccurredAt() time.Time { return e.At }

type ProductUpdatedEvent struct {
	ProductID string
	Fields    []string
	At        time.Time
}

func (e *ProductUpdatedEvent) OccurredAt() time.Time { return e.At }

type ProductActivatedEvent struct {
	ProductID string
	At        time.Time
}

func (e *ProductActivatedEvent) OccurredAt() time.Time { return e.At }

type ProductDeactivatedEvent struct {
	ProductID string
	At        time.Time
}

func (e *ProductDeactivatedEvent) OccurredAt() time.Time { return e.At }

type DiscountAppliedEvent struct {
	ProductID  string
	Percentage *big.Rat
	StartDate  time.Time
	EndDate    time.Time
	At         time.Time
}

func (e *DiscountAppliedEvent) OccurredAt() time.Time { return e.At }

type DiscountRemovedEvent struct {
	ProductID string
	At        time.Time
}

func (e *DiscountRemovedEvent) OccurredAt() time.Time { return e.At }

type ProductArchivedEvent struct {
	ProductID string
	At        time.Time
}

func (e *ProductArchivedEvent) OccurredAt() time.Time { return e.At }
