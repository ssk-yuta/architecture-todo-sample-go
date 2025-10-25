package application

import (
	"todo-ddd/domain"
)

// Command objects

// CreateTodoCommand represents a command to create a todo
type CreateTodoCommand struct {
	Title string
}

// UpdateTodoCommand represents a command to update a todo
type UpdateTodoCommand struct {
	ID        domain.TodoID
	Title     *string
	Completed *bool
}

// DeleteTodoCommand represents a command to delete a todo
type DeleteTodoCommand struct {
	ID domain.TodoID
}

// DTOs (Data Transfer Objects)

// TodoDTO represents a todo for presentation layer
type TodoDTO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// TodoApplicationService handles application logic
type TodoApplicationService struct {
	repo domain.TodoRepository
}

// NewTodoApplicationService creates a new TodoApplicationService
func NewTodoApplicationService(repo domain.TodoRepository) *TodoApplicationService {
	return &TodoApplicationService{repo: repo}
}

// GetAll returns all todos as DTOs
func (s *TodoApplicationService) GetAll() ([]TodoDTO, error) {
	todos, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	dtos := make([]TodoDTO, len(todos))
	for i, todo := range todos {
		dtos[i] = s.toDTO(todo)
	}
	return dtos, nil
}

// GetByID returns a todo by ID as DTO
func (s *TodoApplicationService) GetByID(id domain.TodoID) (*TodoDTO, error) {
	todo, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	dto := s.toDTO(todo)
	return &dto, nil
}

// CreateTodo creates a new todo
func (s *TodoApplicationService) CreateTodo(cmd CreateTodoCommand) (*TodoDTO, error) {
	// Create value object
	title, err := domain.NewTodoTitle(cmd.Title)
	if err != nil {
		return nil, err
	}

	// Create entity
	todo := domain.NewTodo(title)

	// Get next ID
	id, err := s.repo.NextID()
	if err != nil {
		return nil, err
	}
	todo.SetID(id)

	// Save
	if err := s.repo.Save(todo); err != nil {
		return nil, err
	}

	dto := s.toDTO(todo)
	return &dto, nil
}

// UpdateTodo updates a todo
func (s *TodoApplicationService) UpdateTodo(cmd UpdateTodoCommand) (*TodoDTO, error) {
	// Find existing todo
	todo, err := s.repo.FindByID(cmd.ID)
	if err != nil {
		return nil, err
	}

	// Update title if provided
	if cmd.Title != nil {
		newTitle, err := domain.NewTodoTitle(*cmd.Title)
		if err != nil {
			return nil, err
		}
		if err := todo.ChangeTitle(newTitle); err != nil {
			return nil, err
		}
	}

	// Update completed status if provided
	if cmd.Completed != nil {
		if *cmd.Completed {
			todo.MarkAsCompleted()
		} else {
			todo.MarkAsIncomplete()
		}
	}

	// Save
	if err := s.repo.Save(todo); err != nil {
		return nil, err
	}

	dto := s.toDTO(todo)
	return &dto, nil
}

// DeleteTodo deletes a todo
func (s *TodoApplicationService) DeleteTodo(cmd DeleteTodoCommand) error {
	return s.repo.Delete(cmd.ID)
}

// toDTO converts a domain Todo to a DTO
func (s *TodoApplicationService) toDTO(todo *domain.Todo) TodoDTO {
	return TodoDTO{
		ID:        todo.ID().Value(),
		Title:     todo.Title().String(),
		Completed: todo.IsCompleted(),
		CreatedAt: todo.CreatedAt().Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: todo.UpdatedAt().Format("2006-01-02T15:04:05Z07:00"),
	}
}
