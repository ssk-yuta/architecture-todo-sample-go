package domain

import (
	"testing"
)

func TestNewTodoTitle(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{
			name:    "valid title",
			value:   "Buy groceries",
			wantErr: false,
		},
		{
			name:    "empty title",
			value:   "",
			wantErr: true,
		},
		{
			name:    "whitespace only title",
			value:   "   ",
			wantErr: true,
		},
		{
			name:    "title with leading/trailing spaces",
			value:   "  Valid title  ",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, err := NewTodoTitle(tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTodoTitle() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && title.String() == "" {
				t.Error("NewTodoTitle() should return non-empty title")
			}
		})
	}
}

func TestTodoTitle_Equals(t *testing.T) {
	title1, _ := NewTodoTitle("Buy groceries")
	title2, _ := NewTodoTitle("Buy groceries")
	title3, _ := NewTodoTitle("Different title")

	if !title1.Equals(title2) {
		t.Error("Equal titles should return true")
	}

	if title1.Equals(title3) {
		t.Error("Different titles should return false")
	}
}

func TestNewTodoID(t *testing.T) {
	tests := []struct {
		name    string
		value   int
		wantErr bool
	}{
		{
			name:    "valid id",
			value:   1,
			wantErr: false,
		},
		{
			name:    "zero id",
			value:   0,
			wantErr: true,
		},
		{
			name:    "negative id",
			value:   -1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := NewTodoID(tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTodoID() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && id.Value() != tt.value {
				t.Errorf("NewTodoID() value = %v, want %v", id.Value(), tt.value)
			}
		})
	}
}

func TestTodoID_Equals(t *testing.T) {
	id1, _ := NewTodoID(1)
	id2, _ := NewTodoID(1)
	id3, _ := NewTodoID(2)

	if !id1.Equals(id2) {
		t.Error("Equal IDs should return true")
	}

	if id1.Equals(id3) {
		t.Error("Different IDs should return false")
	}
}
