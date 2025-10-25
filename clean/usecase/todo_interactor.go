package usecase

import "todo-clean/entity"

// TodoInteractor implements use cases for todo operations
type TodoInteractor struct {
	repo TodoRepository
}

// NewTodoInteractor creates a new TodoInteractor
func NewTodoInteractor(repo TodoRepository) *TodoInteractor {
	return &TodoInteractor{repo: repo}
}

// GetAll returns all todos
func (i *TodoInteractor) GetAll() ([]*entity.Todo, error) {
	return i.repo.FindAll()
}

// GetByID returns a todo by ID
func (i *TodoInteractor) GetByID(id int) (*entity.Todo, error) {
	return i.repo.FindByID(id)
}

// Create creates a new todo
func (i *TodoInteractor) Create(title string) (*entity.Todo, error) {
	todo := &entity.Todo{
		Title:     title,
		Completed: false,
	}

	if err := todo.Validate(); err != nil {
		return nil, err
	}

	return i.repo.Create(todo)
}

// Update updates a todo
func (i *TodoInteractor) Update(id int, title *string, completed *bool) (*entity.Todo, error) {
	todo, err := i.repo.FindByID(id)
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

	return i.repo.Update(todo)
}

// Delete deletes a todo
func (i *TodoInteractor) Delete(id int) error {
	return i.repo.Delete(id)
}
