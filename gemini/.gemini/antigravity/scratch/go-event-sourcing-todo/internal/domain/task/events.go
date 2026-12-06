package task

import (
	"time"

	"github.com/example/go-event-sourcing-todo/internal/domain"
	"github.com/example/go-event-sourcing-todo/internal/pkg/uuid"
)

const (
	AggregateType = "Task"

	EventTypeCreated            = "TaskCreated"
	EventTypeDescriptionUpdated = "TaskDescriptionUpdated"
	EventTypeCompleted          = "TaskCompleted"
	EventTypeDeleted            = "TaskDeleted"
)

// TaskCreatedEvent is emitted when a new task is created.
type TaskCreatedEvent struct {
	domain.BaseEvent
	Title       string `json:"title"`
	Description string `json:"description"`
}

func NewTaskCreatedEvent(aggregateID string, version int, title, description string) TaskCreatedEvent {
	return TaskCreatedEvent{
		BaseEvent: domain.BaseEvent{
			ID:           uuid.NewV4(),
			AggID:        aggregateID,
			AggType:      AggregateType,
			Type:         EventTypeCreated,
			EventVersion: version,
			Timestamp:    time.Now().UTC(),
		},
		Title:       title,
		Description: description,
	}
}

// TaskDescriptionUpdatedEvent is emitted when task description changes.
type TaskDescriptionUpdatedEvent struct {
	domain.BaseEvent
	NewDescription string `json:"new_description"`
}

func NewTaskDescriptionUpdatedEvent(aggregateID string, version int, newDescription string) TaskDescriptionUpdatedEvent {
	return TaskDescriptionUpdatedEvent{
		BaseEvent: domain.BaseEvent{
			ID:           uuid.NewV4(),
			AggID:        aggregateID,
			AggType:      AggregateType,
			Type:         EventTypeDescriptionUpdated,
			EventVersion: version,
			Timestamp:    time.Now().UTC(),
		},
		NewDescription: newDescription,
	}
}

// TaskCompletedEvent is emitted when a task is completed.
type TaskCompletedEvent struct {
	domain.BaseEvent
}

func NewTaskCompletedEvent(aggregateID string, version int) TaskCompletedEvent {
	return TaskCompletedEvent{
		BaseEvent: domain.BaseEvent{
			ID:           uuid.NewV4(),
			AggID:        aggregateID,
			AggType:      AggregateType,
			Type:         EventTypeCompleted,
			EventVersion: version,
			Timestamp:    time.Now().UTC(),
		},
	}
}

// TaskDeletedEvent is emitted when a task is removed.
type TaskDeletedEvent struct {
	domain.BaseEvent
}

func NewTaskDeletedEvent(aggregateID string, version int) TaskDeletedEvent {
	return TaskDeletedEvent{
		BaseEvent: domain.BaseEvent{
			ID:           uuid.NewV4(),
			AggID:        aggregateID,
			AggType:      AggregateType,
			Type:         EventTypeDeleted,
			EventVersion: version,
			Timestamp:    time.Now().UTC(),
		},
	}
}
