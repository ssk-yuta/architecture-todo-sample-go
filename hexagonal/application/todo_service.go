package application

import (
	"todo-hexagonal/domain"
	"todo-hexagonal/port"
)

// TodoAppService implements the TodoService port
type TodoAppService struct {
	repo port.TodoRepository
}

// NewTodoAppService creates a new TodoAppService
func NewTodoAppService(repo port.TodoRepository) *TodoAppService {
	return &TodoAppService{repo: repo}
}

// GetAll returns all todos
func (s *TodoAppService) GetAll() ([]*domain.Todo, error) {
	return s.repo.FindAll()
}

// GetByID returns a todo by ID
func (s *TodoAppService) GetByID(id int) (*domain.Todo, error) {
	return s.repo.FindByID(id)
}

// Create creates a new todo
func (s *TodoAppService) Create(title string) (*domain.Todo, error) {
	todo := &domain.Todo{
		Title:     title,
		Completed: false,
	}

	if err := todo.Validate(); err != nil {
		return nil, err
	}

	return s.repo.Save(todo)
}

// Update updates a todo
func (s *TodoAppService) Update(id int, title *string, completed *bool) (*domain.Todo, error) {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if title != nil {
		if err := todo.UpdateTitle(*title); err != nil {
			return nil, err
		}
	}

	if completed != nil {
		if *completed {
			todo.MarkAsCompleted()
		} else {
			todo.MarkAsIncomplete()
		}
	}

	return s.repo.Save(todo)
}

// Delete deletes a todo
func (s *TodoAppService) Delete(id int) error {
	return s.repo.Delete(id)
}
