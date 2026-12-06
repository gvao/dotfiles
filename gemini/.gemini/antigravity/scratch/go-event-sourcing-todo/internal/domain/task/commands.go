package task

const (
	CommandNameCreateTask            = "CreateTask"
	CommandNameUpdateTaskDescription = "UpdateTaskDescription"
	CommandNameCompleteTask          = "CompleteTask"
	CommandNameDeleteTask            = "DeleteTask"
)

// CreateTaskCommand initiates creation of a new task.
type CreateTaskCommand struct {
	ID          string
	Title       string
	Description string
}

func (c CreateTaskCommand) CommandName() string { return CommandNameCreateTask }

// UpdateTaskDescriptionCommand requests description change.
type UpdateTaskDescriptionCommand struct {
	ID             string
	NewDescription string
}

func (c UpdateTaskDescriptionCommand) CommandName() string { return CommandNameUpdateTaskDescription }

// CompleteTaskCommand requests marking task as completed.
type CompleteTaskCommand struct {
	ID string
}

func (c CompleteTaskCommand) CommandName() string { return CommandNameCompleteTask }

// DeleteTaskCommand requests task deletion.
type DeleteTaskCommand struct {
	ID string
}

func (c DeleteTaskCommand) CommandName() string { return CommandNameDeleteTask }
