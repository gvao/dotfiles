package eventstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/example/go-event-sourcing-todo/internal/domain"
	"github.com/example/go-event-sourcing-todo/internal/domain/task"
)

var (
	ErrConcurrencyConflict = errors.New("concurrency conflict: aggregate version mismatch")
	ErrAggregateNotFound   = errors.New("aggregate event stream not found")
)

// EventStore defines storage and retrieval for event streams.
type EventStore interface {
	SaveEvents(ctx context.Context, aggregateID string, aggregateType string, events []domain.Event, expectedVersion int) error
	GetEvents(ctx context.Context, aggregateID string) ([]domain.Event, error)
}

// SQLiteEventStore persists events to an SQLite database.
type SQLiteEventStore struct {
	db *sql.DB
}

// NewSQLiteEventStore creates an EventStore backed by SQLite.
func NewSQLiteEventStore(db *sql.DB) *SQLiteEventStore {
	return &SQLiteEventStore{db: db}
}

// Migrate creates the events table and index if they do not exist.
func (s *SQLiteEventStore) Migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS events (
		aggregate_id TEXT NOT NULL,
		aggregate_type TEXT NOT NULL,
		version INTEGER NOT NULL,
		event_type TEXT NOT NULL,
		payload TEXT NOT NULL,
		occurred_at TEXT NOT NULL,
		PRIMARY KEY (aggregate_id, version)
	);
	CREATE INDEX IF NOT EXISTS idx_events_aggregate ON events (aggregate_id, version ASC);
	`
	_, err := s.db.ExecContext(ctx, query)
	return err
}

// SaveEvents atomically checks the expected version and appends events.
func (s *SQLiteEventStore) SaveEvents(ctx context.Context, aggregateID string, aggregateType string, events []domain.Event, expectedVersion int) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Optimistic locking check: query current max version for this aggregate
	var currentVersion int
	queryVersion := `SELECT COALESCE(MAX(version), 0) FROM events WHERE aggregate_id = ?`
	if err := tx.QueryRowContext(ctx, queryVersion, aggregateID).Scan(&currentVersion); err != nil {
		return fmt.Errorf("failed to check aggregate version: %w", err)
	}

	if currentVersion != expectedVersion {
		return fmt.Errorf("%w: expected %d, got %d", ErrConcurrencyConflict, expectedVersion, currentVersion)
	}

	// Insert each event sequentially
	insertQuery := `
	INSERT INTO events (aggregate_id, aggregate_type, version, event_type, payload, occurred_at)
	VALUES (?, ?, ?, ?, ?, ?)
	`
	stmt, err := tx.PrepareContext(ctx, insertQuery)
	if err != nil {
		return fmt.Errorf("failed to prepare insert statement: %w", err)
	}
	defer stmt.Close()

	for _, event := range events {
		payloadBytes, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("failed to marshal event %s: %w", event.EventType(), err)
		}

		_, err = stmt.ExecContext(
			ctx,
			aggregateID,
			aggregateType,
			event.Version(),
			event.EventType(),
			string(payloadBytes),
			event.OccurredAt().Format(time.RFC3339Nano),
		)
		if err != nil {
			return fmt.Errorf("failed to insert event %s: %w", event.EventType(), err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetEvents loads all events for an aggregate sorted by version.
func (s *SQLiteEventStore) GetEvents(ctx context.Context, aggregateID string) ([]domain.Event, error) {
	query := `
	SELECT aggregate_id, aggregate_type, version, event_type, payload, occurred_at
	FROM events
	WHERE aggregate_id = ?
	ORDER BY version ASC
	`
	rows, err := s.db.QueryContext(ctx, query, aggregateID)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var aggID, aggType, eventType, payloadStr, occurredAtStr string
		var version int

		if err := rows.Scan(&aggID, &aggType, &version, &eventType, &payloadStr, &occurredAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}

		evt, err := deserializeEvent(eventType, []byte(payloadStr))
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize event: %w", err)
		}

		events = append(events, evt)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, ErrAggregateNotFound
	}

	return events, nil
}

// deserializeEvent reconstructs concrete domain events from JSON payloads.
func deserializeEvent(eventType string, data []byte) (domain.Event, error) {
	switch eventType {
	case task.EventTypeCreated:
		var e task.TaskCreatedEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return e, nil

	case task.EventTypeDescriptionUpdated:
		var e task.TaskDescriptionUpdatedEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return e, nil

	case task.EventTypeCompleted:
		var e task.TaskCompletedEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return e, nil

	case task.EventTypeDeleted:
		var e task.TaskDeletedEvent
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, err
		}
		return e, nil

	default:
		return nil, fmt.Errorf("unrecognized event type: %s", eventType)
	}
}
