package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo-clean/entity"
	"todo-clean/usecase"

	"github.com/gorilla/mux"
)

// TodoController handles HTTP requests for todos
type TodoController struct {
	interactor *usecase.TodoInteractor
}

// NewTodoController creates a new TodoController
func NewTodoController(interactor *usecase.TodoInteractor) *TodoController {
	return &TodoController{interactor: interactor}
}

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

// HealthCheck handles health check requests
func (c *TodoController) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":       "ok",
		"architecture": "clean",
	})
}

// GetAllTodos handles GET /todos
func (c *TodoController) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := c.interactor.GetAll()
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
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	todo, err := c.interactor.GetByID(id)
	if err == entity.ErrNotFound {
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

	todo, err := c.interactor.Create(req.Title)
	if err == entity.ErrEmptyTitle {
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
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	todo, err := c.interactor.Update(id, req.Title, req.Completed)
	if err == entity.ErrNotFound {
		c.respondError(w, err, http.StatusNotFound)
		return
	}
	if err == entity.ErrEmptyTitle {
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
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		c.respondError(w, err, http.StatusBadRequest)
		return
	}

	err = c.interactor.Delete(id)
	if err == entity.ErrNotFound {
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
