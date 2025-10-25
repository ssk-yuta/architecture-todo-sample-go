package usecase

import (
	"sync"
	"testing"
	"time"
	"todo-clean/entity"
)

// Mock repository for testing
type mockTodoRepository struct {
	mu     sync.RWMutex
	todos  map[int]*entity.Todo
	nextID int
}

func newMockTodoRepository() *mockTodoRepository {
	return &mockTodoRepository{
		todos:  make(map[int]*entity.Todo),
		nextID: 1,
	}
}

func (m *mockTodoRepository) FindAll() ([]*entity.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todos := make([]*entity.Todo, 0, len(m.todos))
	for _, todo := range m.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

func (m *mockTodoRepository) FindByID(id int) (*entity.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todo, exists := m.todos[id]
	if !exists {
		return nil, entity.ErrNotFound
	}
	return todo, nil
}

func (m *mockTodoRepository) Create(todo *entity.Todo) (*entity.Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	todo.ID = m.nextID
	todo.CreatedAt = now
	todo.UpdatedAt = now
	m.todos[todo.ID] = todo
	m.nextID++

	return todo, nil
}

func (m *mockTodoRepository) Update(todo *entity.Todo) (*entity.Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[todo.ID]; !exists {
		return nil, entity.ErrNotFound
	}

	todo.UpdatedAt = time.Now()
	m.todos[todo.ID] = todo
	return todo, nil
}

func (m *mockTodoRepository) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[id]; !exists {
		return entity.ErrNotFound
	}

	delete(m.todos, id)
	return nil
}

// Tests
func TestTodoInteractor_GetAll(t *testing.T) {
	repo := newMockTodoRepository()
	interactor := NewTodoInteractor(repo)

	todos, err := interactor.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetAll() should return empty slice initially, got %d items", len(todos))
	}
}

func TestTodoInteractor_GetByID(t *testing.T) {
	repo := newMockTodoRepository()
	interactor := NewTodoInteractor(repo)

	created, _ := interactor.Create("Test todo")

	// Get existing
	found, err := interactor.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("GetByID() ID = %v, want %v", found.ID, created.ID)
	}

	// Get non-existing
	_, err = interactor.GetByID(9999)
	if err != entity.ErrNotFound {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}
}

func TestTodoInteractor_Create(t *testing.T) {
	repo := newMockTodoRepository()
	interactor := NewTodoInteractor(repo)

	// Valid creation
	todo, err := interactor.Create("Buy groceries")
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
	_, err = interactor.Create("")
	if err != entity.ErrEmptyTitle {
		t.Errorf("Create() error = %v, want ErrEmptyTitle", err)
	}
}

func TestTodoInteractor_Update(t *testing.T) {
	repo := newMockTodoRepository()
	interactor := NewTodoInteractor(repo)

	created, _ := interactor.Create("Original title")

	// Update title only
	newTitle := "Updated title"
	updated, err := interactor.Update(created.ID, &newTitle, nil)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != "Updated title" {
		t.Errorf("Update() title = %v, want %v", updated.Title, "Updated title")
	}

	// Update completed only
	completed := true
	updated, err = interactor.Update(created.ID, nil, &completed)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if !updated.Completed {
		t.Error("Update() should set Completed = true")
	}

	// Update with empty title
	emptyTitle := ""
	_, err = interactor.Update(created.ID, &emptyTitle, nil)
	if err != entity.ErrEmptyTitle {
		t.Errorf("Update() error = %v, want ErrEmptyTitle", err)
	}

	// Update non-existing
	_, err = interactor.Update(9999, &newTitle, nil)
	if err != entity.ErrNotFound {
		t.Errorf("Update() error = %v, want ErrNotFound", err)
	}
}

func TestTodoInteractor_Delete(t *testing.T) {
	repo := newMockTodoRepository()
	interactor := NewTodoInteractor(repo)

	created, _ := interactor.Create("To be deleted")

	// Delete existing
	err := interactor.Delete(created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deleted
	_, err = interactor.GetByID(created.ID)
	if err != entity.ErrNotFound {
		t.Error("Delete() should remove the todo")
	}

	// Delete non-existing
	err = interactor.Delete(9999)
	if err != entity.ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}
