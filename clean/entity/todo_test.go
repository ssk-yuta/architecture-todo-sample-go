package entity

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
