package contracts

import (
	"product-catalog-service/internal/commitplan"
	"time"
)

type OutboxRepo interface {
	InsertMut(eventID, eventType, aggregateID, payload string, createdAt time.Time) commitplan.Mutation
}
