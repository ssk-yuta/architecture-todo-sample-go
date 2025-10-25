package application

import (
	"sync"
	"testing"
	"time"
	"todo-hexagonal/domain"
)

// Mock repository for testing
type mockTodoRepository struct {
	mu     sync.RWMutex
	todos  map[int]*domain.Todo
	nextID int
}

func newMockTodoRepository() *mockTodoRepository {
	return &mockTodoRepository{
		todos:  make(map[int]*domain.Todo),
		nextID: 1,
	}
}

func (m *mockTodoRepository) FindAll() ([]*domain.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todos := make([]*domain.Todo, 0, len(m.todos))
	for _, todo := range m.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

func (m *mockTodoRepository) FindByID(id int) (*domain.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todo, exists := m.todos[id]
	if !exists {
		return nil, domain.ErrNotFound
	}
	return todo, nil
}

func (m *mockTodoRepository) Save(todo *domain.Todo) (*domain.Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if todo.ID == 0 {
		// New todo
		todo.ID = m.nextID
		todo.CreatedAt = now
		m.nextID++
	}
	todo.UpdatedAt = now
	m.todos[todo.ID] = todo

	return todo, nil
}

func (m *mockTodoRepository) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[id]; !exists {
		return domain.ErrNotFound
	}

	delete(m.todos, id)
	return nil
}

// Tests
func TestTodoAppService_GetAll(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoAppService(repo)

	todos, err := service.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetAll() should return empty slice initially, got %d items", len(todos))
	}
}

func TestTodoAppService_GetByID(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoAppService(repo)

	created, _ := service.Create("Test todo")

	// Get existing
	found, err := service.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("GetByID() ID = %v, want %v", found.ID, created.ID)
	}

	// Get non-existing
	_, err = service.GetByID(9999)
	if err != domain.ErrNotFound {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}
}

func TestTodoAppService_Create(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoAppService(repo)

	// Valid creation
	todo, err := service.Create("Buy groceries")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if todo.Title != "Buy groceries" {
		t.Errorf("Create() title = %v, want %v", todo.Title, "Buy groceries")
	}
	if todo.Completed {
		t.Error("Create() should set Completed = false")
	}

	// Empty title
	_, err = service.Create("")
	if err != domain.ErrEmptyTitle {
		t.Errorf("Create() error = %v, want ErrEmptyTitle", err)
	}
}

func TestTodoAppService_Update(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoAppService(repo)

	created, _ := service.Create("Original title")

	// Update title only
	newTitle := "Updated title"
	updated, err := service.Update(created.ID, &newTitle, nil)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != "Updated title" {
		t.Errorf("Update() title = %v, want %v", updated.Title, "Updated title")
	}

	// Update completed only
	completed := true
	updated, err = service.Update(created.ID, nil, &completed)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if !updated.Completed {
		t.Error("Update() should set Completed = true")
	}

	// Update with empty title
	emptyTitle := ""
	_, err = service.Update(created.ID, &emptyTitle, nil)
	if err != domain.ErrEmptyTitle {
		t.Errorf("Update() error = %v, want ErrEmptyTitle", err)
	}

	// Update non-existing
	_, err = service.Update(9999, &newTitle, nil)
	if err != domain.ErrNotFound {
		t.Errorf("Update() error = %v, want ErrNotFound", err)
	}
}

func TestTodoAppService_Delete(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoAppService(repo)

	created, _ := service.Create("To be deleted")

	// Delete existing
	err := service.Delete(created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deleted
	_, err = service.GetByID(created.ID)
	if err != domain.ErrNotFound {
		t.Error("Delete() should remove the todo")
	}

	// Delete non-existing
	err = service.Delete(9999)
	if err != domain.ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}
