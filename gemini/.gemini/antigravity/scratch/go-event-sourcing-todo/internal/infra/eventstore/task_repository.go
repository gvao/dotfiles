package eventstore

import (
	"context"
	"errors"
	"fmt"

	"github.com/example/go-event-sourcing-todo/internal/domain/task"
	"github.com/example/go-event-sourcing-todo/internal/infra/eventbus"
)

// TaskRepository implements task.Repository using EventStore and EventBus.
type TaskRepository struct {
	eventStore EventStore
	eventBus   eventbus.EventBus
}

// NewTaskRepository constructs a TaskRepository.
func NewTaskRepository(store EventStore, bus eventbus.EventBus) *TaskRepository {
	return &TaskRepository{
		eventStore: store,
		eventBus:   bus,
	}
}

// GetByID loads the event history and reconstitutes the Task aggregate.
func (r *TaskRepository) GetByID(ctx context.Context, id string) (*Task, error) {
	events, err := r.eventStore.GetEvents(ctx, id)
	if err != nil {
		if errors.Is(err, ErrAggregateNotFound) {
			return nil, task.ErrTaskNotFound
		}
		return nil, fmt.Errorf("failed to retrieve task events: %w", err)
	}

	t := task.NewTask()
	if err := t.LoadFromHistory(events); err != nil {
		return nil, fmt.Errorf("failed to rehydrate task aggregate: %w", err)
	}

	return t, nil
}

// Save commits uncommitted events to the Event Store and broadcasts them.
func (r *TaskRepository) Save(ctx context.Context, t *task.Task) error {
	uncommitted := t.UncommittedEvents()
	if len(uncommitted) == 0 {
		return nil
	}

	// Expected version before these uncommitted changes were applied
	expectedVersion := t.Version() - len(uncommitted)

	err := r.eventStore.SaveEvents(ctx, t.ID(), task.AggregateType, uncommitted, expectedVersion)
	if err != nil {
		return err
	}

	// Broadcast committed events to the event bus for projections
	for _, event := range uncommitted {
		r.eventBus.Publish(event)
	}

	t.ClearUncommittedEvents()
	return nil
}
