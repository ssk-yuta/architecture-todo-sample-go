package domain

// TodoRepository defines the interface for todo persistence
type TodoRepository interface {
	FindAll() ([]*Todo, error)
	FindByID(id int) (*Todo, error)
	Create(todo *Todo) (*Todo, error)
	Update(todo *Todo) (*Todo, error)
	Delete(id int) error
}
