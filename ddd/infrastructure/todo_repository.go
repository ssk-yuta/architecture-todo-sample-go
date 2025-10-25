package infrastructure

import (
	"sync"
	"todo-ddd/domain"
)

// InMemoryTodoRepository implements domain.TodoRepository using in-memory storage
type InMemoryTodoRepository struct {
	mu     sync.RWMutex
	todos  map[int]*domain.Todo
	nextID int
}

// NewInMemoryTodoRepository creates a new InMemoryTodoRepository
func NewInMemoryTodoRepository() *InMemoryTodoRepository {
	return &InMemoryTodoRepository{
		todos:  make(map[int]*domain.Todo),
		nextID: 1,
	}
}

// FindAll returns all todos
func (r *InMemoryTodoRepository) FindAll() ([]*domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todos := make([]*domain.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

// FindByID finds a todo by ID
func (r *InMemoryTodoRepository) FindByID(id domain.TodoID) (*domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todo, exists := r.todos[id.Value()]
	if !exists {
		return nil, domain.ErrNotFound
	}
	return todo, nil
}

// Save saves a todo
func (r *InMemoryTodoRepository) Save(todo *domain.Todo) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.todos[todo.ID().Value()] = todo
	return nil
}

// Delete deletes a todo by ID
func (r *InMemoryTodoRepository) Delete(id domain.TodoID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.todos[id.Value()]; !exists {
		return domain.ErrNotFound
	}

	delete(r.todos, id.Value())
	return nil
}

// NextID generates the next available ID
func (r *InMemoryTodoRepository) NextID() (domain.TodoID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id, err := domain.NewTodoID(r.nextID)
	if err != nil {
		return domain.TodoID{}, err
	}
	r.nextID++
	return id, nil
}
