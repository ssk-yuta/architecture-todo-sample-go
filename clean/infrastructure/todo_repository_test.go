package infrastructure

import (
	"testing"
	"todo-clean/entity"
)

func TestInMemoryTodoRepository_Create(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	todo := &entity.Todo{
		Title:     "Test todo",
		Completed: false,
	}

	created, err := repo.Create(todo)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID == 0 {
		t.Error("Create() should set ID")
	}
	if created.Title != todo.Title {
		t.Errorf("Create() title = %v, want %v", created.Title, todo.Title)
	}
	if created.CreatedAt.IsZero() {
		t.Error("Create() should set CreatedAt")
	}
	if created.UpdatedAt.IsZero() {
		t.Error("Create() should set UpdatedAt")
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
	repo.Create(&entity.Todo{Title: "Todo 1"})
	repo.Create(&entity.Todo{Title: "Todo 2"})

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

	created, _ := repo.Create(&entity.Todo{Title: "Test todo"})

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
	if err != entity.ErrNotFound {
		t.Errorf("FindByID() error = %v, want ErrNotFound", err)
	}
}

func TestInMemoryTodoRepository_Update(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	created, _ := repo.Create(&entity.Todo{Title: "Original title"})

	// Update
	created.Title = "Updated title"
	created.Completed = true
	updated, err := repo.Update(created)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != "Updated title" {
		t.Errorf("Update() title = %v, want %v", updated.Title, "Updated title")
	}
	if !updated.Completed {
		t.Error("Update() should set Completed = true")
	}

	// Update non-existing
	_, err = repo.Update(&entity.Todo{ID: 9999, Title: "Non-existing"})
	if err != entity.ErrNotFound {
		t.Errorf("Update() error = %v, want ErrNotFound", err)
	}
}

func TestInMemoryTodoRepository_Delete(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	created, _ := repo.Create(&entity.Todo{Title: "To be deleted"})

	// Delete existing
	err := repo.Delete(created.ID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deleted
	_, err = repo.FindByID(created.ID)
	if err != entity.ErrNotFound {
		t.Error("Delete() should remove the todo")
	}

	// Delete non-existing
	err = repo.Delete(9999)
	if err != entity.ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}
}

func TestInMemoryTodoRepository_Concurrent(t *testing.T) {
	repo := NewInMemoryTodoRepository()

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(n int) {
			repo.Create(&entity.Todo{Title: "Concurrent todo"})
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	todos, _ := repo.FindAll()
	if len(todos) != 10 {
		t.Errorf("Concurrent Create() should create 10 todos, got %d", len(todos))
	}
}
