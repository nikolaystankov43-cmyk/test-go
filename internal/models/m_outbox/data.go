package m_outbox

import (
	"cloud.google.com/go/spanner"
	"time"
)

type Row struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	Status      string
	CreatedAt   time.Time
	ProcessedAt spanner.NullTime
}

func InsertMut(eventID, eventType, aggregateID, payload string, createdAt time.Time) *spanner.Mutation {
	return spanner.Insert("outbox_events",
		[]string{EventID, EventType, AggregateID, Payload, Status, CreatedAt},
		[]interface{}{eventID, eventType, aggregateID, payload, StatusPending, createdAt},
	)
}
