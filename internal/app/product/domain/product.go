package domain

import (
	"math/big"
	"time"
)

type ProductStatus string

const (
	ProductStatusDraft    ProductStatus = "draft"
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusArchived ProductStatus = "archived"
)

type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

func NewProduct(id, name, description, category string, basePrice Money, now time.Time) (*Product, error) {
	if name == "" || category == "" {
		return nil, ErrInvalidInput
	}
	if basePrice.rat != nil && basePrice.rat.Sign() <= 0 {
		return nil, ErrInvalidPrice
	}
	ct := NewChangeTracker()
	ct.MarkDirty(FieldName)
	ct.MarkDirty(FieldDescription)
	ct.MarkDirty(FieldCategory)
	ct.MarkDirty(FieldStatus)
	p := &Product{
		id: id, name: name, description: description, category: category,
		basePrice: basePrice, status: ProductStatusDraft,
		createdAt: now, updatedAt: now, changes: ct, events: nil,
	}
	p.events = append(p.events, &ProductCreatedEvent{
		ProductID: id, Name: name, Category: category, BasePrice: basePrice, OccurredAt: now,
	})
	return p, nil
}

func ReconstituteProduct(id, name, description, category string, basePrice Money, discount *Discount,
	status ProductStatus, createdAt, updatedAt time.Time, archivedAt *time.Time) *Product {
	return &Product{
		id: id, name: name, description: description, category: category,
		basePrice: basePrice, discount: discount, status: status,
		createdAt: createdAt, updatedAt: updatedAt, archivedAt: archivedAt,
		changes: NewChangeTracker(), events: nil,
	}
}

func (p *Product) ID() string                  { return p.id }
func (p *Product) Name() string               { return p.name }
func (p *Product) Description() string       { return p.description }
func (p *Product) Category() string          { return p.category }
func (p *Product) BasePrice() Money          { return p.basePrice }
func (p *Product) Discount() *Discount        { return p.discount }
func (p *Product) Status() ProductStatus      { return p.status }
func (p *Product) CreatedAt() time.Time      { return p.createdAt }
func (p *Product) UpdatedAt() time.Time       { return p.updatedAt }
func (p *Product) ArchivedAt() *time.Time    { return p.archivedAt }
func (p *Product) Changes() *ChangeTracker    { return p.changes }

func (p *Product) DomainEvents() []DomainEvent {
	out := p.events
	p.events = nil
	return out
}

func (p *Product) UpdateDetails(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	p.name, p.description, p.category = name, description, category
	p.updatedAt = now
	p.changes.MarkDirty(FieldName)
	p.changes.MarkDirty(FieldDescription)
	p.changes.MarkDirty(FieldCategory)
	p.events = append(p.events, &ProductUpdatedEvent{
		ProductID: p.id, Name: name, Description: description, Category: category, OccurredAt: now,
	})
	return nil
}

func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductActivatedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductDeactivatedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

func (p *Product) ApplyDiscount(d *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if !d.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}
	p.discount = d
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID: p.id, Percent: d.Percentage(), StartDate: d.StartDate(), EndDate: d.EndDate(), OccurredAt: now,
	})
	return nil
}

func (p *Product) RemoveDiscount(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountRemovedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductArchived
	}
	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	p.events = append(p.events, &ProductArchivedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

func (p *Product) EffectivePriceAt(now time.Time) Money {
	if p.basePrice.rat == nil {
		return p.basePrice
	}
	if p.discount == nil || !p.discount.IsValidAt(now) {
		return p.basePrice
	}
	mult := new(big.Rat).Sub(big.NewRat(1, 1), big.NewRat(int64(p.discount.Percentage()), 100))
	return NewMoneyFromRat(new(big.Rat).Mul(p.basePrice.rat, mult))
}
