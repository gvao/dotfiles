package task

import (
	"context"
)

// Repository defines the contract for loading and persisting the Task aggregate.
type Repository interface {
	GetByID(ctx context.Context, id string) (*Task, error)
	Save(ctx context.Context, task *Task) error
}
