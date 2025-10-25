package port

import "todo-hexagonal/domain"

// TodoService defines the port for todo use cases (driving port)
type TodoService interface {
	GetAll() ([]*domain.Todo, error)
	GetByID(id int) (*domain.Todo, error)
	Create(title string) (*domain.Todo, error)
	Update(id int, title *string, completed *bool) (*domain.Todo, error)
	Delete(id int) error
}

// TodoRepository defines the port for todo persistence (driven port)
type TodoRepository interface {
	FindAll() ([]*domain.Todo, error)
	FindByID(id int) (*domain.Todo, error)
	Save(todo *domain.Todo) (*domain.Todo, error)
	Delete(id int) error
}
