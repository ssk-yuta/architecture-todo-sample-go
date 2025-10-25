package domain

// TodoRepository defines the interface for todo persistence
type TodoRepository interface {
	FindAll() ([]*Todo, error)
	FindByID(id TodoID) (*Todo, error)
	Save(todo *Todo) error
	Delete(id TodoID) error
	NextID() (TodoID, error)
}
