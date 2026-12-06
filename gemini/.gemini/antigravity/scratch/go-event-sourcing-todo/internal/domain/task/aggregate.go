package task

import (
	"errors"
	"fmt"
	"strings"

	"github.com/example/go-event-sourcing-todo/internal/domain"
)

type TaskStatus string

const (
	StatusNone      TaskStatus = ""
	StatusPending   TaskStatus = "PENDING"
	StatusCompleted TaskStatus = "COMPLETED"
	StatusDeleted   TaskStatus = "DELETED"
)

var (
	ErrTaskAlreadyExists        = errors.New("task already exists")
	ErrTaskNotFound             = errors.New("task not found")
	ErrInvalidTaskTitle         = errors.New("task title cannot be empty")
	ErrTaskAlreadyCompleted     = errors.New("task is already completed")
	ErrTaskAlreadyDeleted       = errors.New("task is already deleted")
	ErrCannotModifyCompletedTask = errors.New("cannot modify a completed task")
	ErrCannotModifyDeletedTask   = errors.New("cannot modify a deleted task")
	ErrUnknownEventType         = errors.New("unknown event type")
)

// Task is the Aggregate Root representing a task entity.
type Task struct {
	id                string
	title             string
	description       string
	status            TaskStatus
	version           int
	uncommittedEvents []domain.Event
}

// NewTask initializes an empty Task aggregate.
func NewTask() *Task {
	return &Task{
		status:            StatusNone,
		version:           0,
		uncommittedEvents: make([]domain.Event, 0),
	}
}

// Getters
func (t *Task) ID() string          { return t.id }
func (t *Task) Title() string       { return t.title }
func (t *Task) Description() string { return t.description }
func (t *Task) Status() TaskStatus  { return t.status }
func (t *Task) Version() int        { return t.version }

// UncommittedEvents returns events that haven't been stored yet.
func (t *Task) UncommittedEvents() []domain.Event {
	return t.uncommittedEvents
}

// ClearUncommittedEvents clears the slice of pending events after persistence.
func (t *Task) ClearUncommittedEvents() {
	t.uncommittedEvents = make([]domain.Event, 0)
}

// Create handles creating a new task aggregate.
func (t *Task) Create(id, title, description string) error {
	if t.status != StatusNone {
		return ErrTaskAlreadyExists
	}
	if strings.TrimSpace(title) == "" {
		return ErrInvalidTaskTitle
	}

	nextVersion := t.version + 1
	event := NewTaskCreatedEvent(id, nextVersion, strings.TrimSpace(title), strings.TrimSpace(description))
	t.recordChange(event)
	return nil
}

// UpdateDescription updates the task description if the task is active.
func (t *Task) UpdateDescription(newDescription string) error {
	if t.status == StatusNone {
		return ErrTaskNotFound
	}
	if t.status == StatusCompleted {
		return ErrCannotModifyCompletedTask
	}
	if t.status == StatusDeleted {
		return ErrCannotModifyDeletedTask
	}

	nextVersion := t.version + 1
	event := NewTaskDescriptionUpdatedEvent(t.id, nextVersion, strings.TrimSpace(newDescription))
	t.recordChange(event)
	return nil
}

// Complete marks the task as completed.
func (t *Task) Complete() error {
	if t.status == StatusNone {
		return ErrTaskNotFound
	}
	if t.status == StatusDeleted {
		return ErrCannotModifyDeletedTask
	}
	if t.status == StatusCompleted {
		return ErrTaskAlreadyCompleted
	}

	nextVersion := t.version + 1
	event := NewTaskCompletedEvent(t.id, nextVersion)
	t.recordChange(event)
	return nil
}

// Delete marks the task as deleted.
func (t *Task) Delete() error {
	if t.status == StatusNone {
		return ErrTaskNotFound
	}
	if t.status == StatusDeleted {
		return ErrTaskAlreadyDeleted
	}

	nextVersion := t.version + 1
	event := NewTaskDeletedEvent(t.id, nextVersion)
	t.recordChange(event)
	return nil
}

// Apply updates the aggregate's internal state based on an event.
func (t *Task) Apply(event domain.Event) error {
	switch e := event.(type) {
	case TaskCreatedEvent:
		t.id = e.AggregateID()
		t.title = e.Title
		t.description = e.Description
		t.status = StatusPending
		t.version = e.Version()

	case TaskDescriptionUpdatedEvent:
		t.description = e.NewDescription
		t.version = e.Version()

	case TaskCompletedEvent:
		t.status = StatusCompleted
		t.version = e.Version()

	case TaskDeletedEvent:
		t.status = StatusDeleted
		t.version = e.Version()

	default:
		return fmt.Errorf("%w: %s", ErrUnknownEventType, event.EventType())
	}
	return nil
}

// recordChange applies the event and queues it as an uncommitted change.
func (t *Task) recordChange(event domain.Event) {
	_ = t.Apply(event)
	t.uncommittedEvents = append(t.uncommittedEvents, event)
}

// LoadFromHistory rehydrates the aggregate state from an ordered event stream.
func (t *Task) LoadFromHistory(events []domain.Event) error {
	for _, event := range events {
		if err := t.Apply(event); err != nil {
			return err
		}
	}
	return nil
}
