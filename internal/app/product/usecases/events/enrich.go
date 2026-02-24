package events

import (
	"encoding/json"
	"product-catalog-service/internal/app/product/domain"
	"time"

	"github.com/google/uuid"
)

type Enriched struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	CreatedAt   time.Time
}

func Enrich(ev domain.DomainEvent, now time.Time) Enriched {
	var (
		eventType   string
		aggregateID string
		payload     interface{}
		at          time.Time
	)
	switch e := ev.(type) {
	case *domain.ProductCreatedEvent:
		eventType = "product.created"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{"name": e.Name, "category": e.Category}
	case *domain.ProductUpdatedEvent:
		eventType = "product.updated"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{"name": e.Name, "description": e.Description, "category": e.Category}
	case *domain.ProductActivatedEvent:
		eventType = "product.activated"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{}
	case *domain.ProductDeactivatedEvent:
		eventType = "product.deactivated"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{}
	case *domain.DiscountAppliedEvent:
		eventType = "discount.applied"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{"percent": e.Percent, "start_date": e.StartDate, "end_date": e.EndDate}
	case *domain.DiscountRemovedEvent:
		eventType = "discount.removed"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{}
	case *domain.ProductArchivedEvent:
		eventType = "product.archived"
		aggregateID = e.ProductID
		at = e.OccurredAt
		payload = map[string]interface{}{}
	default:
		eventType = "unknown"
		aggregateID = ""
		at = now
		payload = map[string]interface{}{}
	}
	raw, _ := json.Marshal(payload)
	return Enriched{
		EventID:     uuid.New().String(),
		EventType:   eventType,
		AggregateID: aggregateID,
		Payload:     string(raw),
		CreatedAt:   at,
	}
}
