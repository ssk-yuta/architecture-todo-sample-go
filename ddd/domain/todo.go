package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("todo not found")
)

// Todo is the aggregate root for the todo entity
type Todo struct {
	id        TodoID
	title     TodoTitle
	completed bool
	createdAt time.Time
	updatedAt time.Time
}

// NewTodo creates a new Todo (factory method)
func NewTodo(title TodoTitle) *Todo {
	now := time.Now()
	return &Todo{
		title:     title,
		completed: false,
		createdAt: now,
		updatedAt: now,
	}
}

// ReconstructTodo reconstructs a Todo from persistence (used by repository)
func ReconstructTodo(id TodoID, title TodoTitle, completed bool, createdAt, updatedAt time.Time) *Todo {
	return &Todo{
		id:        id,
		title:     title,
		completed: completed,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// ID returns the todo's ID
func (t *Todo) ID() TodoID {
	return t.id
}

// HasID returns true if the todo has an ID
func (t *Todo) HasID() bool {
	return t.id.Value() > 0
}

// SetID sets the todo's ID (only called by repository)
func (t *Todo) SetID(id TodoID) {
	t.id = id
}

// Title returns the todo's title
func (t *Todo) Title() TodoTitle {
	return t.title
}

// ChangeTitle changes the todo's title
func (t *Todo) ChangeTitle(newTitle TodoTitle) error {
	t.title = newTitle
	t.updatedAt = time.Now()
	return nil
}

// IsCompleted returns whether the todo is completed
func (t *Todo) IsCompleted() bool {
	return t.completed
}

// MarkAsCompleted marks the todo as completed
func (t *Todo) MarkAsCompleted() {
	t.completed = true
	t.updatedAt = time.Now()
}

// MarkAsIncomplete marks the todo as incomplete
func (t *Todo) MarkAsIncomplete() {
	t.completed = false
	t.updatedAt = time.Now()
}

// CreatedAt returns the creation timestamp
func (t *Todo) CreatedAt() time.Time {
	return t.createdAt
}

// UpdatedAt returns the last update timestamp
func (t *Todo) UpdatedAt() time.Time {
	return t.updatedAt
}
