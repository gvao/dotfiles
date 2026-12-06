package http

import (
	"net/http"
)

// NewRouter constructs a http.ServeMux using Go 1.22+ method-based route patterns.
func NewRouter(handler *TaskHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", handler.CreateTask)
	mux.HandleFunc("GET /tasks", handler.ListTasks)
	mux.HandleFunc("GET /tasks/{id}", handler.GetTask)
	mux.HandleFunc("PUT /tasks/{id}", handler.UpdateDescription)
	mux.HandleFunc("PATCH /tasks/{id}/complete", handler.CompleteTask)
	mux.HandleFunc("DELETE /tasks/{id}", handler.DeleteTask)

	return mux
}
