package domain

import (
	"testing"
	"time"
)

func TestTodo_Validate(t *testing.T) {
	tests := []struct {
		name    string
		todo    *Todo
		wantErr bool
	}{
		{
			name: "valid todo",
			todo: &Todo{
				ID:        1,
				Title:     "Buy groceries",
				Completed: false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "empty title",
			todo: &Todo{
				ID:        1,
				Title:     "",
				Completed: false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			wantErr: true,
		},
		{
			name: "whitespace only title",
			todo: &Todo{
				ID:        1,
				Title:     "   ",
				Completed: false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.todo.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != ErrEmptyTitle {
				t.Errorf("Validate() error = %v, want ErrEmptyTitle", err)
			}
		})
	}
}

func TestTodo_MarkAsCompleted(t *testing.T) {
	todo := &Todo{
		ID:        1,
		Title:     "Test todo",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if todo.Completed {
		t.Error("Todo should not be completed initially")
	}

	todo.MarkAsCompleted()

	if !todo.Completed {
		t.Error("MarkAsCompleted() should set Completed to true")
	}
}

func TestTodo_MarkAsIncomplete(t *testing.T) {
	todo := &Todo{
		ID:        1,
		Title:     "Test todo",
		Completed: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if !todo.Completed {
		t.Error("Todo should be completed initially")
	}

	todo.MarkAsIncomplete()

	if todo.Completed {
		t.Error("MarkAsIncomplete() should set Completed to false")
	}
}

func TestTodo_UpdateTitle(t *testing.T) {
	todo := &Todo{
		ID:        1,
		Title:     "Original title",
		Completed: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Valid update
	err := todo.UpdateTitle("New title")
	if err != nil {
		t.Fatalf("UpdateTitle() error = %v", err)
	}
	if todo.Title != "New title" {
		t.Errorf("UpdateTitle() title = %v, want %v", todo.Title, "New title")
	}

	// Empty title
	err = todo.UpdateTitle("")
	if err != ErrEmptyTitle {
		t.Errorf("UpdateTitle() error = %v, want ErrEmptyTitle", err)
	}

	// Whitespace only title
	err = todo.UpdateTitle("   ")
	if err != ErrEmptyTitle {
		t.Errorf("UpdateTitle() error = %v, want ErrEmptyTitle", err)
	}
}
