package service

import (
	"todo-layered/domain"
)

// TodoService handles business logic for todos
type TodoService struct {
	repo domain.TodoRepository
}

// NewTodoService creates a new TodoService
func NewTodoService(repo domain.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

// GetAll returns all todos
func (s *TodoService) GetAll() ([]*domain.Todo, error) {
	return s.repo.FindAll()
}

// GetByID returns a todo by ID
func (s *TodoService) GetByID(id int) (*domain.Todo, error) {
	return s.repo.FindByID(id)
}

// Create creates a new todo
func (s *TodoService) Create(title string) (*domain.Todo, error) {
	todo := &domain.Todo{
		Title:     title,
		Completed: false,
	}

	if err := todo.Validate(); err != nil {
		return nil, err
	}

	return s.repo.Create(todo)
}

// Update updates a todo
func (s *TodoService) Update(id int, title *string, completed *bool) (*domain.Todo, error) {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if title != nil {
		todo.Title = *title
	}
	if completed != nil {
		todo.Completed = *completed
	}

	if err := todo.Validate(); err != nil {
		return nil, err
	}

	return s.repo.Update(todo)
}

// Delete deletes a todo
func (s *TodoService) Delete(id int) error {
	return s.repo.Delete(id)
}
