package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo-ddd/application"
	"todo-ddd/domain"

	"github.com/gorilla/mux"
)

// TodoController handles HTTP requests for todos
type TodoController struct {
	appService *application.TodoApplicationService
}

// NewTodoController creates a new TodoController
func NewTodoController(appService *application.TodoApplicationService) *TodoController {
	return &TodoController{appService: appService}
}

// Request/Response DTOs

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
func (c *TodoController) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":       "ok",
		"architecture": "ddd",
	})
}

// GetAllTodos handles GET /todos
func (c *TodoController) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := c.appService.GetAll()
	if err != nil {
		c.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

// GetTodo handles GET /todos/{id}
func (c *TodoController) GetTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idValue, err := strconv.Atoi(vars["id"])
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	id, err := domain.NewTodoID(idValue)
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	todo, err := c.appService.GetByID(id)
	if err == domain.ErrNotFound {
		c.respondError(w, err, http.StatusNotFound)
		return
	}
	if err != nil {
		c.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// CreateTodo handles POST /todos
func (c *TodoController) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	cmd := application.CreateTodoCommand{
		Title: req.Title,
	}

	todo, err := c.appService.CreateTodo(cmd)
	if err == domain.ErrEmptyTitle {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}
	if err != nil {
		c.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(todo)
}

// UpdateTodo handles PUT /todos/{id}
func (c *TodoController) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idValue, err := strconv.Atoi(vars["id"])
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	id, err := domain.NewTodoID(idValue)
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	cmd := application.UpdateTodoCommand{
		ID:        id,
		Title:     req.Title,
		Completed: req.Completed,
	}

	todo, err := c.appService.UpdateTodo(cmd)
	if err == domain.ErrNotFound {
		c.respondError(w, err, http.StatusNotFound)
		return
	}
	if err == domain.ErrEmptyTitle {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}
	if err != nil {
		c.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

// DeleteTodo handles DELETE /todos/{id}
func (c *TodoController) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idValue, err := strconv.Atoi(vars["id"])
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	id, err := domain.NewTodoID(idValue)
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	cmd := application.DeleteTodoCommand{
		ID: id,
	}

	err = c.appService.DeleteTodo(cmd)
	if err == domain.ErrNotFound {
		c.respondError(w, err, http.StatusNotFound)
		return
	}
	if err != nil {
		c.respondError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// respondError sends an error response
func (c *TodoController) respondError(w http.ResponseWriter, err error, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
}
