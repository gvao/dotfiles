package projection

import (
	"context"
	"fmt"
	"log"

	"github.com/example/go-event-sourcing-todo/internal/domain"
	"github.com/example/go-event-sourcing-todo/internal/domain/task"
)

// TaskProjectionHandler handles domain events and updates the read model projection.
type TaskProjectionHandler struct {
	repo Repository
}

// NewTaskProjectionHandler creates a projection handler.
func NewTaskProjectionHandler(repo Repository) *TaskProjectionHandler {
	return &TaskProjectionHandler{repo: repo}
}

// Handle routes incoming events to the appropriate projection update logic.
func (h *TaskProjectionHandler) Handle(ctx context.Context, event domain.Event) error {
	switch e := event.(type) {
	case task.TaskCreatedEvent:
		log.Printf("[Projection] Applying TaskCreatedEvent for task ID: %s (v%d)", e.AggregateID(), e.Version())
		model := &TaskReadModel{
			ID:          e.AggregateID(),
			Title:       e.Title,
			Description: e.Description,
			Status:      string(task.StatusPending),
			Version:     e.Version(),
			CreatedAt:   e.OccurredAt(),
			UpdatedAt:   e.OccurredAt(),
		}
		return h.repo.Insert(ctx, model)

	case task.TaskDescriptionUpdatedEvent:
		log.Printf("[Projection] Applying TaskDescriptionUpdatedEvent for task ID: %s (v%d)", e.AggregateID(), e.Version())
		return h.repo.UpdateDescription(ctx, e.AggregateID(), e.NewDescription, e.Version(), e.OccurredAt())

	case task.TaskCompletedEvent:
		log.Printf("[Projection] Applying TaskCompletedEvent for task ID: %s (v%d)", e.AggregateID(), e.Version())
		return h.repo.UpdateStatus(ctx, e.AggregateID(), string(task.StatusCompleted), e.Version(), e.OccurredAt())

	case task.TaskDeletedEvent:
		log.Printf("[Projection] Applying TaskDeletedEvent for task ID: %s (v%d)", e.AggregateID(), e.Version())
		return h.repo.UpdateStatus(ctx, e.AggregateID(), string(task.StatusDeleted), e.Version(), e.OccurredAt())

	default:
		return fmt.Errorf("projection handler received unhandled event type: %s", event.EventType())
	}
}
