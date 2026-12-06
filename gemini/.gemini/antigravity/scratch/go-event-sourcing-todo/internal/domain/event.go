package domain

import "time"

// Event represents an immutable domain event.
type Event interface {
	EventID() string
	AggregateID() string
	AggregateType() string
	EventType() string
	Version() int
	OccurredAt() time.Time
}

// BaseEvent provides common properties for domain events.
type BaseEvent struct {
	ID            string    `json:"id"`
	AggID         string    `json:"aggregate_id"`
	AggType       string    `json:"aggregate_type"`
	Type          string    `json:"event_type"`
	EventVersion  int       `json:"version"`
	Timestamp     time.Time `json:"occurred_at"`
}

func (e BaseEvent) EventID() string          { return e.ID }
func (e BaseEvent) AggregateID() string      { return e.AggID }
func (e BaseEvent) AggregateType() string    { return e.AggType }
func (e BaseEvent) EventType() string        { return e.Type }
func (e BaseEvent) Version() int             { return e.EventVersion }
func (e BaseEvent) OccurredAt() time.Time    { return e.Timestamp }
