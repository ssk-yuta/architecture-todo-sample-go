package presentation

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"todo-ddd/application"
	"todo-ddd/infrastructure"

	"github.com/gorilla/mux"
)

func setupController() *TodoController {
	repo := infrastructure.NewInMemoryTodoRepository()
	appService := application.NewTodoApplicationService(repo)
	return NewTodoController(appService)
}

func TestHealthCheck(t *testing.T) {
	controller := setupController()

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	controller.HealthCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HealthCheck() status = %v, want %v", w.Code, http.StatusOK)
	}

	var response map[string]string
	json.NewDecoder(w.Body).Decode(&response)

	if response["status"] != "ok" {
		t.Errorf("HealthCheck() status = %v, want ok", response["status"])
	}
	if response["architecture"] != "ddd" {
		t.Errorf("HealthCheck() architecture = %v, want ddd", response["architecture"])
	}
}

func TestGetAllTodos(t *testing.T) {
	controller := setupController()

	req := httptest.NewRequest("GET", "/todos", nil)
	w := httptest.NewRecorder()

	controller.GetAllTodos(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetAllTodos() status = %v, want %v", w.Code, http.StatusOK)
	}

	var todos []map[string]interface{}
	json.NewDecoder(w.Body).Decode(&todos)

	if len(todos) != 0 {
		t.Errorf("GetAllTodos() should return empty array initially, got %d items", len(todos))
	}
}

func TestCreateTodo(t *testing.T) {
	controller := setupController()

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid todo",
			body:       `{"title":"Buy groceries"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "empty title",
			body:       `{"title":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "whitespace title",
			body:       `{"title":"   "}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid json",
			body:       `{invalid}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/todos", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			controller.CreateTodo(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("CreateTodo() status = %v, want %v", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusCreated {
				var todo map[string]interface{}
				json.NewDecoder(w.Body).Decode(&todo)
				if todo["title"] == "" {
					t.Error("CreateTodo() should return todo with title")
				}
				if todo["id"] == 0 {
					t.Error("CreateTodo() should return todo with ID")
				}
			}
		})
	}
}

func TestGetTodo(t *testing.T) {
	controller := setupController()

	// Create a todo first
	createReq := httptest.NewRequest("POST", "/todos", bytes.NewBufferString(`{"title":"Test todo"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	controller.CreateTodo(createW, createReq)

	var created map[string]interface{}
	json.NewDecoder(createW.Body).Decode(&created)
	id := int(created["id"].(float64))

	// Test get existing
	req := httptest.NewRequest("GET", "/todos/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	controller.GetTodo(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetTodo() status = %v, want %v", w.Code, http.StatusOK)
	}

	var todo map[string]interface{}
	json.NewDecoder(w.Body).Decode(&todo)
	if int(todo["id"].(float64)) != id {
		t.Errorf("GetTodo() id = %v, want %v", int(todo["id"].(float64)), id)
	}

	// Test get non-existing
	req = httptest.NewRequest("GET", "/todos/9999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9999"})
	w = httptest.NewRecorder()

	controller.GetTodo(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("GetTodo() status = %v, want %v", w.Code, http.StatusNotFound)
	}
}

func TestUpdateTodo(t *testing.T) {
	controller := setupController()

	// Create a todo first
	createReq := httptest.NewRequest("POST", "/todos", bytes.NewBufferString(`{"title":"Original"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	controller.CreateTodo(createW, createReq)

	// Test update
	req := httptest.NewRequest("PUT", "/todos/1", bytes.NewBufferString(`{"title":"Updated","completed":true}`))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	controller.UpdateTodo(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusOK)
	}

	var todo map[string]interface{}
	json.NewDecoder(w.Body).Decode(&todo)
	if todo["title"] != "Updated" {
		t.Errorf("UpdateTodo() title = %v, want Updated", todo["title"])
	}
	if todo["completed"] != true {
		t.Error("UpdateTodo() should set completed = true")
	}

	// Test update non-existing
	req = httptest.NewRequest("PUT", "/todos/9999", bytes.NewBufferString(`{"title":"Updated"}`))
	req.Header.Set("Content-Type", "application/json")
	req = mux.SetURLVars(req, map[string]string{"id": "9999"})
	w = httptest.NewRecorder()

	controller.UpdateTodo(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("UpdateTodo() status = %v, want %v", w.Code, http.StatusNotFound)
	}
}

func TestDeleteTodo(t *testing.T) {
	controller := setupController()

	// Create a todo first
	createReq := httptest.NewRequest("POST", "/todos", bytes.NewBufferString(`{"title":"To delete"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	controller.CreateTodo(createW, createReq)

	// Test delete
	req := httptest.NewRequest("DELETE", "/todos/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	controller.DeleteTodo(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("DeleteTodo() status = %v, want %v", w.Code, http.StatusNoContent)
	}

	// Test delete non-existing
	req = httptest.NewRequest("DELETE", "/todos/9999", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9999"})
	w = httptest.NewRecorder()

	controller.DeleteTodo(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("DeleteTodo() status = %v, want %v", w.Code, http.StatusNotFound)
	}
}
