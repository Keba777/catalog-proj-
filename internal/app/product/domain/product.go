package domain

import (
	"time"
)

type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "ACTIVE"
	ProductStatusInactive ProductStatus = "INACTIVE"
	ProductStatusArchived ProductStatus = "ARCHIVED"
)

type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time

	changes *ChangeTracker
	events  []DomainEvent
}

// NewProduct creates a new Product aggregate.
func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) *Product {
	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusInactive,
		createdAt:   now,
		updatedAt:   now,
		changes:     NewChangeTracker(),
	}
	p.events = append(p.events, &ProductCreatedEvent{ProductID: id, At: now})
	return p
}

// Reconstitute (Factory for Read Model)
func Reconstitute(id, name, description, category string, basePrice *Money, status ProductStatus, discount *Discount, createdAt, updatedAt time.Time) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		changes:     NewChangeTracker(),
	}
}

// Business Methods

func (p *Product) UpdateDetails(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}

	if p.name != name {
		p.name = name
		p.changes.MarkDirty(FieldName)
	}
	if p.description != description {
		p.description = description
		p.changes.MarkDirty(FieldDescription)
	}
	if p.category != category {
		p.category = category
		p.changes.MarkDirty(FieldCategory)
	}

	if len(p.changes.Fields()) > 0 {
		p.updatedAt = now
		p.events = append(p.events, &ProductUpdatedEvent{ProductID: p.id, Fields: p.changes.Fields(), At: now})
	}
	return nil
}

func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status != ProductStatusActive {
		p.status = ProductStatusActive
		p.updatedAt = now
		p.changes.MarkDirty(FieldStatus)
		p.events = append(p.events, &ProductActivatedEvent{ProductID: p.id, At: now})
	}
	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.status != ProductStatusInactive {
		p.status = ProductStatusInactive
		p.updatedAt = now
		p.changes.MarkDirty(FieldStatus)
		p.events = append(p.events, &ProductDeactivatedEvent{ProductID: p.id, At: now})
	}
	return nil
}

func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}

	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID:  p.id,
		Percentage: discount.Percentage(),
		StartDate:  discount.StartDate(),
		EndDate:    discount.EndDate(),
		At:         now,
	})
	return nil
}

func (p *Product) RemoveDiscount(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	if p.discount != nil {
		p.discount = nil
		p.updatedAt = now
		p.changes.MarkDirty(FieldDiscount)
		p.events = append(p.events, &DiscountRemovedEvent{ProductID: p.id, At: now})
	}
	return nil
}

func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return nil // Already archived
	}
	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	p.events = append(p.events, &ProductArchivedEvent{ProductID: p.id, At: now})
	return nil
}

// Getters

func (p *Product) ID() string              { return p.id }
func (p *Product) Name() string            { return p.name }
func (p *Product) Description() string     { return p.description }
func (p *Product) Category() string        { return p.category }
func (p *Product) BasePrice() *Money       { return p.basePrice }
func (p *Product) Discount() *Discount     { return p.discount }
func (p *Product) Status() ProductStatus   { return p.status }
func (p *Product) CreatedAt() time.Time    { return p.createdAt }
func (p *Product) UpdatedAt() time.Time    { return p.updatedAt }
func (p *Product) ArchivedAt() *time.Time  { return p.archivedAt }
func (p *Product) Changes() *ChangeTracker { return p.changes }
func (p *Product) Events() []DomainEvent   { return p.events }

func (p *Product) EffectivePrice(now time.Time) *Money {
	if p.discount != nil && p.discount.IsValidAt(now) {
		reduction := p.basePrice.Mul(p.discount.Percentage())
		return p.basePrice.Sub(reduction)
	}
	return p.basePrice
}
