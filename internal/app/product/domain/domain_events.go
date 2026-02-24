package domain

import "time"

type DomainEvent interface{ eventMarker() }

type ProductCreatedEvent struct {
	ProductID  string
	Name       string
	Category   string
	BasePrice  Money
	OccurredAt time.Time
}
func (ProductCreatedEvent) eventMarker() {}

type ProductUpdatedEvent struct {
	ProductID   string
	Name        string
	Description string
	Category    string
	OccurredAt  time.Time
}
func (ProductUpdatedEvent) eventMarker() {}

type ProductActivatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}
func (ProductActivatedEvent) eventMarker() {}

type ProductDeactivatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}
func (ProductDeactivatedEvent) eventMarker() {}

type DiscountAppliedEvent struct {
	ProductID  string
	Percent    int
	StartDate  time.Time
	EndDate    time.Time
	OccurredAt time.Time
}
func (DiscountAppliedEvent) eventMarker() {}

type DiscountRemovedEvent struct {
	ProductID  string
	OccurredAt time.Time
}
func (DiscountRemovedEvent) eventMarker() {}

type ProductArchivedEvent struct {
	ProductID  string
	OccurredAt time.Time
}
func (ProductArchivedEvent) eventMarker() {}
