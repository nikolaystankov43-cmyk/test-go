package repo

import (
	"product-catalog-service/internal/commitplan"
	commitplanspanner "product-catalog-service/internal/commitplan/spanner"
	"product-catalog-service/internal/models/m_outbox"
	"time"
)

type OutboxRepo struct{}

func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{}
}

func (r *OutboxRepo) InsertMut(eventID, eventType, aggregateID, payload string, createdAt time.Time) commitplan.Mutation {
	return commitplanspanner.Mutation(m_outbox.InsertMut(eventID, eventType, aggregateID, payload, createdAt))
}
