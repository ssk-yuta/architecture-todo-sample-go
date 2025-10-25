package domain

import (
	"testing"
)

func TestNewTodo(t *testing.T) {
	title, _ := NewTodoTitle("Buy groceries")

	todo := NewTodo(title)

	if todo.Title().String() != "Buy groceries" {
		t.Errorf("NewTodo() title = %v, want %v", todo.Title().String(), "Buy groceries")
	}
	if todo.IsCompleted() {
		t.Error("NewTodo() should create incomplete todo")
	}
	if todo.CreatedAt().IsZero() {
		t.Error("NewTodo() should set CreatedAt")
	}
	if todo.UpdatedAt().IsZero() {
		t.Error("NewTodo() should set UpdatedAt")
	}
}

func TestTodo_MarkAsCompleted(t *testing.T) {
	title, _ := NewTodoTitle("Test todo")
	todo := NewTodo(title)

	if todo.IsCompleted() {
		t.Error("Todo should not be completed initially")
	}

	todo.MarkAsCompleted()

	if !todo.IsCompleted() {
		t.Error("MarkAsCompleted() should set completed to true")
	}
}

func TestTodo_MarkAsIncomplete(t *testing.T) {
	title, _ := NewTodoTitle("Test todo")
	todo := NewTodo(title)
	todo.MarkAsCompleted()

	if !todo.IsCompleted() {
		t.Error("Todo should be completed")
	}

	todo.MarkAsIncomplete()

	if todo.IsCompleted() {
		t.Error("MarkAsIncomplete() should set completed to false")
	}
}

func TestTodo_ChangeTitle(t *testing.T) {
	oldTitle, _ := NewTodoTitle("Original title")
	todo := NewTodo(oldTitle)

	// Valid title change
	newTitle, _ := NewTodoTitle("New title")
	err := todo.ChangeTitle(newTitle)
	if err != nil {
		t.Fatalf("ChangeTitle() error = %v", err)
	}
	if todo.Title().String() != "New title" {
		t.Errorf("ChangeTitle() title = %v, want %v", todo.Title().String(), "New title")
	}
}

func TestTodo_SetID(t *testing.T) {
	title, _ := NewTodoTitle("Test todo")
	todo := NewTodo(title)

	if todo.HasID() {
		t.Error("New todo should not have ID")
	}

	id, _ := NewTodoID(1)
	todo.SetID(id)

	if !todo.HasID() {
		t.Error("SetID() should set ID")
	}
	if todo.ID().Value() != 1 {
		t.Errorf("SetID() id = %v, want %v", todo.ID().Value(), 1)
	}
}
