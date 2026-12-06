package commandbus

import (
	"context"
	"fmt"

	"github.com/example/go-event-sourcing-todo/internal/domain"
	"github.com/example/go-event-sourcing-todo/internal/domain/task"
)

// TaskCommandHandler coordinates domain execution for task commands.
type TaskCommandHandler struct {
	repo task.Repository
}

// NewTaskCommandHandler creates a new TaskCommandHandler.
func NewTaskCommandHandler(repo task.Repository) *TaskCommandHandler {
	return &TaskCommandHandler{repo: repo}
}

// RegisterHandlers registers all task command handlers into the bus.
func (h *TaskCommandHandler) RegisterHandlers(bus *Bus) error {
	commands := map[string]CommandHandler{
		task.CommandNameCreateTask:            CommandHandlerFunc(h.handleCreateTask),
		task.CommandNameUpdateTaskDescription: CommandHandlerFunc(h.handleUpdateTaskDescription),
		task.CommandNameCompleteTask:          CommandHandlerFunc(h.handleCompleteTask),
		task.CommandNameDeleteTask:            CommandHandlerFunc(h.handleDeleteTask),
	}

	for name, handler := range commands {
		if err := bus.Register(name, handler); err != nil {
			return err
		}
	}
	return nil
}

func (h *TaskCommandHandler) handleCreateTask(ctx context.Context, cmd domain.Command) error {
	c, ok := cmd.(task.CreateTaskCommand)
	if !ok {
		return fmt.Errorf("unexpected command type: %T", cmd)
	}

	t := task.NewTask()
	if err := t.Create(c.ID, c.Title, c.Description); err != nil {
		return err
	}

	return h.repo.Save(ctx, t)
}

func (h *TaskCommandHandler) handleUpdateTaskDescription(ctx context.Context, cmd domain.Command) error {
	c, ok := cmd.(task.UpdateTaskDescriptionCommand)
	if !ok {
		return fmt.Errorf("unexpected command type: %T", cmd)
	}

	t, err := h.repo.GetByID(ctx, c.ID)
	if err != nil {
		return err
	}

	if err := t.UpdateDescription(c.NewDescription); err != nil {
		return err
	}

	return h.repo.Save(ctx, t)
}

func (h *TaskCommandHandler) handleCompleteTask(ctx context.Context, cmd domain.Command) error {
	c, ok := cmd.(task.CompleteTaskCommand)
	if !ok {
		return fmt.Errorf("unexpected command type: %T", cmd)
	}

	t, err := h.repo.GetByID(ctx, c.ID)
	if err != nil {
		return err
	}

	if err := t.Complete(); err != nil {
		return err
	}

	return h.repo.Save(ctx, t)
}

func (h *TaskCommandHandler) handleDeleteTask(ctx context.Context, cmd domain.Command) error {
	c, ok := cmd.(task.DeleteTaskCommand)
	if !ok {
		return fmt.Errorf("unexpected command type: %T", cmd)
	}

	t, err := h.repo.GetByID(ctx, c.ID)
	if err != nil {
		return err
	}

	if err := t.Delete(); err != nil {
		return err
	}

	return h.repo.Save(ctx, t)
}
