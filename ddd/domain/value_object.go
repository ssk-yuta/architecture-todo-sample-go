package domain

import (
	"errors"
	"strings"
)

var (
	ErrEmptyTitle   = errors.New("title cannot be empty")
	ErrInvalidTodoID = errors.New("todo ID must be positive")
)

// TodoTitle is a value object representing a todo's title
type TodoTitle struct {
	value string
}

// NewTodoTitle creates a new TodoTitle with validation
func NewTodoTitle(value string) (TodoTitle, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return TodoTitle{}, ErrEmptyTitle
	}
	return TodoTitle{value: trimmed}, nil
}

// String returns the string value of the title
func (t TodoTitle) String() string {
	return t.value
}

// Equals checks if two TodoTitle instances are equal
func (t TodoTitle) Equals(other TodoTitle) bool {
	return t.value == other.value
}

// TodoID is a value object representing a todo's ID
type TodoID struct {
	value int
}

// NewTodoID creates a new TodoID with validation
func NewTodoID(value int) (TodoID, error) {
	if value <= 0 {
		return TodoID{}, ErrInvalidTodoID
	}
	return TodoID{value: value}, nil
}

// Value returns the integer value of the ID
func (id TodoID) Value() int {
	return id.value
}

// Equals checks if two TodoID instances are equal
func (id TodoID) Equals(other TodoID) bool {
	return id.value == other.value
}
