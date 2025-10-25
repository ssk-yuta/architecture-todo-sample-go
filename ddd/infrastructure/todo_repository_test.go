package infrastructure

import (
	"testing"
	"todo-ddd/domain"
)

func TestInMemoryTodoRepository_NextID(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	id1, err := repo.NextID()
	if err != nil {
		t.Fatalf("NextID() error = %v", err)
	}
	if id1.Value() != 1 {
		t.Errorf("NextID() = %v, want 1", id1.Value())
	}

	id2, err := repo.NextID()
	if err != nil {
		t.Fatalf("NextID() error = %v", err)
	}
	if id2.Value() != 2 {
		t.Errorf("NextID() = %v, want 2", id2.Value())
	}
}

func TestInMemoryTodoRepository_Save(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	title, _ := domain.NewTodoTitle("Test todo")
	todo := domain.NewTodo(title)

	id, _ := repo.NextID()
	todo.SetID(id)

	err := repo.Save(todo)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify saved
	found, err := repo.FindByID(id)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found.Title().String() != "Test todo" {
		t.Errorf("Save() title = %v, want %v", found.Title().String(), "Test todo")
	}
}

func TestInMemoryTodoRepository_FindAll(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	// Initially empty
	todos, err := repo.FindAll()
	if err != nil {
		t.Fatalf("FindAll() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("FindAll() should return empty slice initially, got %d items", len(todos))
	}

	// Create some todos
	title1, _ := domain.NewTodoTitle("Todo 1")
	todo1 := domain.NewTodo(title1)
	id1, _ := repo.NextID()
	todo1.SetID(id1)
	repo.Save(todo1)

	title2, _ := domain.NewTodoTitle("Todo 2")
	todo2 := domain.NewTodo(title2)
	id2, _ := repo.NextID()
	todo2.SetID(id2)
	repo.Save(todo2)

	todos, err = repo.FindAll()
	if err != nil {
		t.Fatalf("FindAll() error = %v", err)
	}
	if len(todos) != 2 {
		t.Errorf("FindAll() should return 2 todos, got %d", len(todos))
	}
}

func TestInMemoryTodoRepository_FindByID(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	title, _ := domain.NewTodoTitle("Test todo")
	todo := domain.NewTodo(title)
	id, _ := repo.NextID()
	todo.SetID(id)
	repo.Save(todo)

	// Find existing
	found, err := repo.FindByID(id)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if !found.ID().Equals(id) {
		t.Errorf("FindByID() ID = %v, want %v", found.ID().Value(), id.Value())
	}

	// Find non-existing
	invalidID, _ := domain.NewTodoID(9999)
	_, err = repo.FindByID(invalidID)
	if err != domain.ErrNotFound {
		t.Errorf("FindByID() error = %v, want ErrNotFound", err)
	}
}

func TestInMemoryTodoRepository_Delete(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	title, _ := domain.NewTodoTitle("To be deleted")
	todo := domain.NewTodo(title)
	id, _ := repo.NextID()
	todo.SetID(id)
	repo.Save(todo)

	// Delete existing
	err := repo.Delete(id)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deleted
	_, err = repo.FindByID(id)
	if err != domain.ErrNotFound {
		t.Error("Delete() should remove the todo")
	}

	// Delete non-existing
	invalidID, _ := domain.NewTodoID(9999)
	err = repo.Delete(invalidID)
	if err != domain.ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}

func TestInMemoryTodoRepository_Concurrent(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(n int) {
			title, _ := domain.NewTodoTitle("Concurrent todo")
			todo := domain.NewTodo(title)
			id, _ := repo.NextID()
			todo.SetID(id)
			repo.Save(todo)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	todos, _ := repo.FindAll()
	if len(todos) != 10 {
		t.Errorf("Concurrent Save() should create 10 todos, got %d", len(todos))
	}
}
