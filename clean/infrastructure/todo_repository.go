package infrastructure

import (
	"sync"
	"time"
	"todo-clean/entity"
)

// InMemoryTodoRepository implements usecase.TodoRepository using in-memory storage
type InMemoryTodoRepository struct {
	mu     sync.RWMutex
	todos  map[int]*entity.Todo
	nextID int
}

// NewInMemoryTodoRepository creates a new InMemoryTodoRepository
func NewInMemoryTodoRepository() *InMemoryTodoRepository {
	return &InMemoryTodoRepository{
		todos:  make(map[int]*entity.Todo),
		nextID: 1,
	}
}

// FindAll returns all todos
func (r *InMemoryTodoRepository) FindAll() ([]*entity.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todos := make([]*entity.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

// FindByID finds a todo by ID
func (r *InMemoryTodoRepository) FindByID(id int) (*entity.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todo, exists := r.todos[id]
	if !exists {
		return nil, entity.ErrNotFound
	}
	return todo, nil
}

// Create creates a new todo
func (r *InMemoryTodoRepository) Create(todo *entity.Todo) (*entity.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	todo.ID = r.nextID
	todo.CreatedAt = now
	todo.UpdatedAt = now
	r.todos[todo.ID] = todo
	r.nextID++

	return todo, nil
}

// Update updates an existing todo
func (r *InMemoryTodoRepository) Update(todo *entity.Todo) (*entity.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[todo.ID]; !exists {
		return nil, entity.ErrNotFound
	}

	todo.UpdatedAt = time.Now()
	r.todos[todo.ID] = todo
	return todo, nil
}

// Delete deletes a todo by ID
func (r *InMemoryTodoRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[id]; !exists {
		return entity.ErrNotFound
	}

	delete(r.todos, id)
	return nil
}
