package adapter

import (
	"testing"
	"todo-hexagonal/domain"
)

func TestInMemoryTodoRepository_Save_Create(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	todo := &domain.Todo{
		Title:     "Test todo",
		Completed: false,
	}

	saved, err := repo.Save(todo)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if saved.ID == 0 {
		t.Error("Save() should set ID for new todo")
	}
	if saved.Title != todo.Title {
		t.Errorf("Save() title = %v, want %v", saved.Title, todo.Title)
	}
	if saved.CreatedAt.IsZero() {
		t.Error("Save() should set CreatedAt for new todo")
	}
	if saved.UpdatedAt.IsZero() {
		t.Error("Save() should set UpdatedAt for new todo")
	}
}

func TestInMemoryTodoRepository_Save_Update(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	// Create a todo
	todo := &domain.Todo{
		Title:     "Original title",
		Completed: false,
	}
	created, _ := repo.Save(todo)

	// Update the todo
	created.Title = "Updated title"
	created.Completed = true
	updated, err := repo.Save(created)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if updated.Title != "Updated title" {
		t.Errorf("Save() title = %v, want %v", updated.Title, "Updated title")
	}
	if !updated.Completed {
		t.Error("Save() should update Completed")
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
	repo.Save(&domain.Todo{Title: "Todo 1"})
	repo.Save(&domain.Todo{Title: "Todo 2"})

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

	created, _ := repo.Save(&domain.Todo{Title: "Test todo"})

	// Find existing
	found, err := repo.FindByID(created.ID)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if found.ID != created.ID {
		t.Errorf("FindByID() ID = %v, want %v", found.ID, created.ID)
	}

	// Find non-existing
	_, err = repo.FindByID(9999)
	if err != domain.ErrNotFound {
		t.Errorf("FindByID() error = %v, want ErrNotFound", err)
	}
}

func TestInMemoryTodoRepository_Delete(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	created, _ := repo.Save(&domain.Todo{Title: "To be deleted"})

	// Delete existing
	err := repo.Delete(created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deleted
	_, err = repo.FindByID(created.ID)
	if err != domain.ErrNotFound {
		t.Error("Delete() should remove the todo")
	}

	// Delete non-existing
	err = repo.Delete(9999)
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
			repo.Save(&domain.Todo{Title: "Concurrent todo"})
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
