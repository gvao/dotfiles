package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/example/go-event-sourcing-todo/internal/domain/task"
	"github.com/example/go-event-sourcing-todo/internal/infra/commandbus"
	"github.com/example/go-event-sourcing-todo/internal/infra/eventstore"
	"github.com/example/go-event-sourcing-todo/internal/infra/projection"
	"github.com/example/go-event-sourcing-todo/internal/pkg/uuid"
)

// TaskHandler orchestrates HTTP requests for tasks.
type TaskHandler struct {
	bus      *commandbus.Bus
	readRepo projection.Repository
}

// NewTaskHandler creates an instance of TaskHandler.
func NewTaskHandler(bus *commandbus.Bus, readRepo projection.Repository) *TaskHandler {
	return &TaskHandler{
		bus:      bus,
		readRepo: readRepo,
	}
}

type createTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateDescriptionRequest struct {
	Description string `json:"description"`
}

// CreateTask handles POST /tasks.
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	taskID := uuid.NewV4()
	cmd := task.CreateTaskCommand{
		ID:          taskID,
		Title:       req.Title,
		Description: req.Description,
	}

	if err := h.bus.Dispatch(r.Context(), cmd); err != nil {
		h.handleDomainError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{
		"id":      taskID,
		"message": "task creation command accepted",
	})
}

// GetTask handles GET /tasks/{id}.
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "id parameter missing"})
		return
	}

	taskModel, err := h.readRepo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, projection.ErrTaskNotFoundInReadModel) {
			respondJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
			return
		}
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, taskModel)
}

// ListTasks handles GET /tasks.
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.readRepo.ListAll(r.Context())
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, tasks)
}

// UpdateDescription handles PUT /tasks/{id}.
func (h *TaskHandler) UpdateDescription(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "id parameter missing"})
		return
	}

	var req updateDescriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	cmd := task.UpdateTaskDescriptionCommand{
		ID:             id,
		NewDescription: req.Description,
	}

	if err := h.bus.Dispatch(r.Context(), cmd); err != nil {
		h.handleDomainError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"id":      id,
		"message": "task description update command accepted",
	})
}

// CompleteTask handles PATCH /tasks/{id}/complete.
func (h *TaskHandler) CompleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "id parameter missing"})
		return
	}

	cmd := task.CompleteTaskCommand{ID: id}
	if err := h.bus.Dispatch(r.Context(), cmd); err != nil {
		h.handleDomainError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"id":      id,
		"message": "task completion command accepted",
	})
}

// DeleteTask handles DELETE /tasks/{id}.
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "id parameter missing"})
		return
	}

	cmd := task.DeleteTaskCommand{ID: id}
	if err := h.bus.Dispatch(r.Context(), cmd); err != nil {
		h.handleDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) handleDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, task.ErrTaskNotFound):
		respondJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, task.ErrInvalidTaskTitle):
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, task.ErrTaskAlreadyExists):
		respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, eventstore.ErrConcurrencyConflict):
		respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, task.ErrTaskAlreadyCompleted),
		errors.Is(err, task.ErrTaskAlreadyDeleted),
		errors.Is(err, task.ErrCannotModifyCompletedTask),
		errors.Is(err, task.ErrCannotModifyDeletedTask):
		respondJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	default:
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
}

func respondJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}
