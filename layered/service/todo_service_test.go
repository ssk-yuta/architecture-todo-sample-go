package service

import (
	"testing"
	"todo-layered/domain"
	"todo-layered/repository"
)

func TestTodoService_GetAll(t *testing.T) {
	repo := repository.NewInMemoryTodoRepository()
	service := NewTodoService(repo)

	// Initially empty
	todos, err := service.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(todos) != 0 {
		t.Errorf("GetAll() should return empty slice initially, got %d items", len(todos))
	}
}

func TestTodoService_GetByID(t *testing.T) {
	repo := repository.NewInMemoryTodoRepository()
	service := NewTodoService(repo)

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

func TestTodoService_Create(t *testing.T) {
	repo := repository.NewInMemoryTodoRepository()
	service := NewTodoService(repo)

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

	// Whitespace only title
	_, err = service.Create("   ")
	if err != domain.ErrEmptyTitle {
		t.Errorf("Create() error = %v, want ErrEmptyTitle", err)
	}
}

func TestTodoService_Update(t *testing.T) {
	repo := repository.NewInMemoryTodoRepository()
	service := NewTodoService(repo)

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
	if updated.Completed {
		t.Error("Update() should not change Completed when not specified")
	}

	// Update completed only
	completed := true
	updated, err = service.Update(created.ID, nil, &completed)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != "Updated title" {
		t.Error("Update() should not change Title when not specified")
	}
	if !updated.Completed {
		t.Error("Update() should set Completed = true")
	}

	// Update both
	newTitle2 := "Final title"
	completed2 := false
	updated, err = service.Update(created.ID, &newTitle2, &completed2)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != "Final title" {
		t.Errorf("Update() title = %v, want %v", updated.Title, "Final title")
	}
	if updated.Completed {
		t.Error("Update() should set Completed = false")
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

func TestTodoService_Delete(t *testing.T) {
	repo := repository.NewInMemoryTodoRepository()
	service := NewTodoService(repo)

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
