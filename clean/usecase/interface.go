package usecase

import "todo-clean/entity"

// TodoRepository defines the interface for todo persistence (defined in usecase for dependency inversion)
type TodoRepository interface {
	FindAll() ([]*entity.Todo, error)
	FindByID(id int) (*entity.Todo, error)
	Create(todo *entity.Todo) (*entity.Todo, error)
	Update(todo *entity.Todo) (*entity.Todo, error)
	Delete(id int) error
}
