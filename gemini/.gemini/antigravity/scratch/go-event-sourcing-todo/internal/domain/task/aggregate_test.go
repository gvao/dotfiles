package task_test

import (
	"testing"

	"github.com/example/go-event-sourcing-todo/internal/domain/task"
)

func TestTaskAggregate_Lifecycle(t *testing.T) {
	t.Run("Create task successfully", func(t *testing.T) {
		tsk := task.NewTask()
		err := tsk.Create("task-1", "Learn Event Sourcing", "Study CQRS and event streams")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tsk.ID() != "task-1" {
			t.Errorf("expected ID task-1, got %s", tsk.ID())
		}
		if tsk.Title() != "Learn Event Sourcing" {
			t.Errorf("expected Title 'Learn Event Sourcing', got %s", tsk.Title())
		}
		if tsk.Status() != task.StatusPending {
			t.Errorf("expected Status %s, got %s", task.StatusPending, tsk.Status())
		}
		if tsk.Version() != 1 {
			t.Errorf("expected Version 1, got %d", tsk.Version())
		}
		if len(tsk.UncommittedEvents()) != 1 {
			t.Errorf("expected 1 uncommitted event, got %d", len(tsk.UncommittedEvents()))
		}
	})

	t.Run("Cannot create task with empty title", func(t *testing.T) {
		tsk := task.NewTask()
		err := tsk.Create("task-2", "   ", "description")
		if err != task.ErrInvalidTaskTitle {
			t.Fatalf("expected ErrInvalidTaskTitle, got %v", err)
		}
	})

	t.Run("Cannot create already existing task", func(t *testing.T) {
		tsk := task.NewTask()
		_ = tsk.Create("task-3", "Task 3", "")
		err := tsk.Create("task-3", "Task 3 again", "")
		if err != task.ErrTaskAlreadyExists {
			t.Fatalf("expected ErrTaskAlreadyExists, got %v", err)
		}
	})

	t.Run("Update description", func(t *testing.T) {
		tsk := task.NewTask()
		_ = tsk.Create("task-4", "Task 4", "Initial description")
		tsk.ClearUncommittedEvents()

		err := tsk.UpdateDescription("Updated description")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if tsk.Description() != "Updated description" {
			t.Errorf("expected updated description, got %s", tsk.Description())
		}
		if tsk.Version() != 2 {
			t.Errorf("expected Version 2, got %d", tsk.Version())
		}
	})

	t.Run("Complete task", func(t *testing.T) {
		tsk := task.NewTask()
		_ = tsk.Create("task-5", "Task 5", "")

		err := tsk.Complete()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tsk.Status() != task.StatusCompleted {
			t.Errorf("expected status %s, got %s", task.StatusCompleted, tsk.Status())
		}

		// Cannot complete again
		err = tsk.Complete()
		if err != task.ErrTaskAlreadyCompleted {
			t.Errorf("expected ErrTaskAlreadyCompleted, got %v", err)
		}

		// Cannot modify completed task
		err = tsk.UpdateDescription("new desc")
		if err != task.ErrCannotModifyCompletedTask {
			t.Errorf("expected ErrCannotModifyCompletedTask, got %v", err)
		}
	})

	t.Run("Delete task", func(t *testing.T) {
		tsk := task.NewTask()
		_ = tsk.Create("task-6", "Task 6", "")

		err := tsk.Delete()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tsk.Status() != task.StatusDeleted {
			t.Errorf("expected status %s, got %s", task.StatusDeleted, tsk.Status())
		}

		// Cannot delete again
		err = tsk.Delete()
		if err != task.ErrTaskAlreadyDeleted {
			t.Errorf("expected ErrTaskAlreadyDeleted, got %v", err)
		}

		// Cannot modify deleted task
		err = tsk.UpdateDescription("new desc")
		if err != task.ErrCannotModifyDeletedTask {
			t.Errorf("expected ErrCannotModifyDeletedTask, got %v", err)
		}
	})

	t.Run("Rehydrate state via LoadFromHistory", func(t *testing.T) {
		tskOriginal := task.NewTask()
		_ = tskOriginal.Create("task-7", "Original Title", "Original Desc")
		_ = tskOriginal.UpdateDescription("Rehydrated Desc")
		_ = tskOriginal.Complete()

		history := tskOriginal.UncommittedEvents()
		if len(history) != 3 {
			t.Fatalf("expected 3 events, got %d", len(history))
		}

		// Replay onto new instance
		tskReplayed := task.NewTask()
		err := tskReplayed.LoadFromHistory(history)
		if err != nil {
			t.Fatalf("rehydration failed: %v", err)
		}

		if tskReplayed.ID() != "task-7" {
			t.Errorf("expected ID task-7, got %s", tskReplayed.ID())
		}
		if tskReplayed.Title() != "Original Title" {
			t.Errorf("expected Title 'Original Title', got %s", tskReplayed.Title())
		}
		if tskReplayed.Description() != "Rehydrated Desc" {
			t.Errorf("expected Description 'Rehydrated Desc', got %s", tskReplayed.Description())
		}
		if tskReplayed.Status() != task.StatusCompleted {
			t.Errorf("expected Status COMPLETED, got %s", tskReplayed.Status())
		}
		if tskReplayed.Version() != 3 {
			t.Errorf("expected Version 3, got %d", tskReplayed.Version())
		}
		if len(tskReplayed.UncommittedEvents()) != 0 {
			t.Errorf("expected 0 uncommitted events on replayed aggregate, got %d", len(tskReplayed.UncommittedEvents()))
		}
	})
}
