package adapter

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo-hexagonal/domain"
	"todo-hexagonal/port"

	"github.com/gorilla/mux"
)

// TodoHTTPAdapter is the HTTP adapter (driving adapter)
type TodoHTTPAdapter struct {
	service port.TodoService
}

// NewTodoHTTPAdapter creates a new TodoHTTPAdapter
func NewTodoHTTPAdapter(service port.TodoService) *TodoHTTPAdapter {
	return &TodoHTTPAdapter{service: service}
}

// DTOs (Data Transfer Objects)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// CreateTodoRequest represents a request to create a todo
type CreateTodoRequest struct {
	Title string `json:"title"`
}

// UpdateTodoRequest represents a request to update a todo
type UpdateTodoRequest struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}

// HTTP Handlers

// HealthCheck handles health check requests
func (a *TodoHTTPAdapter) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":       "ok",
		"architecture": "hexagonal",
	})
}

// GetAllTodos handles GET /todos
func (a *TodoHTTPAdapter) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := a.service.GetAll()
	if err != nil {
		a.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

// GetTodo handles GET /todos/{id}
func (a *TodoHTTPAdapter) GetTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}

	todo, err := a.service.GetByID(id)
	if err == domain.ErrNotFound {
		a.respondError(w, err, http.StatusNotFound)
		return
	}
	if err != nil {
		a.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// CreateTodo handles POST /todos
func (a *TodoHTTPAdapter) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}

	todo, err := a.service.Create(req.Title)
	if err == domain.ErrEmptyTitle {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}
	if err != nil {
		a.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

// UpdateTodo handles PUT /todos/{id}
func (a *TodoHTTPAdapter) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}

	todo, err := a.service.Update(id, req.Title, req.Completed)
	if err == domain.ErrNotFound {
		a.respondError(w, err, http.StatusNotFound)
		return
	}
	if err == domain.ErrEmptyTitle {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}
	if err != nil {
		a.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// DeleteTodo handles DELETE /todos/{id}
func (a *TodoHTTPAdapter) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		a.respondError(w, err, http.StatusBadRequest)
		return
	}

	err = a.service.Delete(id)
	if err == domain.ErrNotFound {
		a.respondError(w, err, http.StatusNotFound)
		return
	}
	if err != nil {
		a.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// respondError sends an error response
func (a *TodoHTTPAdapter) respondError(w http.ResponseWriter, err error, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
}
