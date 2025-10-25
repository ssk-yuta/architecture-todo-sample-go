package application

import (
	"sync"
	"testing"
	"todo-ddd/domain"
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

func (m *mockTodoRepository) FindByID(id domain.TodoID) (*domain.Todo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	todo, exists := m.todos[id.Value()]
	if !exists {
		return nil, domain.ErrNotFound
	}
	return todo, nil
}

func (m *mockTodoRepository) Save(todo *domain.Todo) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.todos[todo.ID().Value()] = todo
	return nil
}

func (m *mockTodoRepository) Delete(id domain.TodoID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.todos[id.Value()]; !exists {
		return domain.ErrNotFound
	}

	delete(m.todos, id.Value())
	return nil
}

func (m *mockTodoRepository) NextID() (domain.TodoID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id, _ := domain.NewTodoID(m.nextID)
	m.nextID++
	return id, nil
}

// Tests
func TestTodoApplicationService_GetAll(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoApplicationService(repo)

	todos, err := service.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetAll() should return empty slice initially, got %d items", len(todos))
	}
}

func TestTodoApplicationService_GetByID(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoApplicationService(repo)

	cmd := CreateTodoCommand{Title: "Test todo"}
	created, _ := service.CreateTodo(cmd)

	// Get existing
	id, _ := domain.NewTodoID(created.ID)
	found, err := service.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("GetByID() ID = %v, want %v", found.ID, created.ID)
	}

	// Get non-existing
	invalidID, _ := domain.NewTodoID(9999)
	_, err = service.GetByID(invalidID)
	if err != domain.ErrNotFound {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}
}

func TestTodoApplicationService_CreateTodo(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoApplicationService(repo)

	// Valid creation
	cmd := CreateTodoCommand{Title: "Buy groceries"}
	dto, err := service.CreateTodo(cmd)
	if err != nil {
		t.Fatalf("CreateTodo() error = %v", err)
	}
	if dto.Title != "Buy groceries" {
		t.Errorf("CreateTodo() title = %v, want %v", dto.Title, "Buy groceries")
	}
	if dto.Completed {
		t.Error("CreateTodo() should set Completed = false")
	}

	// Empty title
	invalidCmd := CreateTodoCommand{Title: ""}
	_, err = service.CreateTodo(invalidCmd)
	if err != domain.ErrEmptyTitle {
		t.Errorf("CreateTodo() error = %v, want ErrEmptyTitle", err)
	}
}

func TestTodoApplicationService_UpdateTodo(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoApplicationService(repo)

	createCmd := CreateTodoCommand{Title: "Original title"}
	created, _ := service.CreateTodo(createCmd)

	id, _ := domain.NewTodoID(created.ID)

	// Update title only
	newTitle := "Updated title"
	updateCmd := UpdateTodoCommand{
		ID:    id,
		Title: &newTitle,
	}
	updated, err := service.UpdateTodo(updateCmd)
	if err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if updated.Title != "Updated title" {
		t.Errorf("UpdateTodo() title = %v, want %v", updated.Title, "Updated title")
	}

	// Update completed only
	completed := true
	updateCmd2 := UpdateTodoCommand{
		ID:        id,
		Completed: &completed,
	}
	updated, err = service.UpdateTodo(updateCmd2)
	if err != nil {
		t.Fatalf("UpdateTodo() error = %v", err)
	}
	if !updated.Completed {
		t.Error("UpdateTodo() should set Completed = true")
	}

	// Update with empty title
	emptyTitle := ""
	invalidCmd := UpdateTodoCommand{
		ID:    id,
		Title: &emptyTitle,
	}
	_, err = service.UpdateTodo(invalidCmd)
	if err != domain.ErrEmptyTitle {
		t.Errorf("UpdateTodo() error = %v, want ErrEmptyTitle", err)
	}

	// Update non-existing
	invalidID, _ := domain.NewTodoID(9999)
	updateCmd3 := UpdateTodoCommand{
		ID:    invalidID,
		Title: &newTitle,
	}
	_, err = service.UpdateTodo(updateCmd3)
	if err != domain.ErrNotFound {
		t.Errorf("UpdateTodo() error = %v, want ErrNotFound", err)
	}
}

func TestTodoApplicationService_DeleteTodo(t *testing.T) {
	repo := newMockTodoRepository()
	service := NewTodoApplicationService(repo)

	createCmd := CreateTodoCommand{Title: "To be deleted"}
	created, _ := service.CreateTodo(createCmd)

	id, _ := domain.NewTodoID(created.ID)

	// Delete existing
	deleteCmd := DeleteTodoCommand{ID: id}
	err := service.DeleteTodo(deleteCmd)
	if err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}

	// Verify deleted
	_, err = service.GetByID(id)
	if err != domain.ErrNotFound {
		t.Error("DeleteTodo() should remove the todo")
	}

	// Delete non-existing
	invalidID, _ := domain.NewTodoID(9999)
	deleteCmd2 := DeleteTodoCommand{ID: invalidID}
	err = service.DeleteTodo(deleteCmd2)
	if err != domain.ErrNotFound {
		t.Errorf("DeleteTodo() error = %v, want ErrNotFound", err)
	}
}
