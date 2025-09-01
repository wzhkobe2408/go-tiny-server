package service

import (
	"go-tiny-server/model"
	"time"
)

// TodoService defines the interface for todo operations
type TodoService interface {
	CreateTodo(title, description string) (*model.Todo, error)
	GetTodo(id int) (*model.Todo, error)
	GetAllTodos() ([]*model.Todo, error)
	UpdateTodo(id int, title, description string, completed bool) (*model.Todo, error)
	DeleteTodo(id int) error
}

// todoServiceImpl implements TodoService
type todoServiceImpl struct {
	repo model.TodoRepository
}

// NewTodoService creates a new todo service
func NewTodoService(repo model.TodoRepository) TodoService {
	return &todoServiceImpl{
		repo: repo,
	}
}

// CreateTodo adds a new todo
func (s *todoServiceImpl) CreateTodo(title, description string) (*model.Todo, error) {
	return s.repo.Create(title, description)
}

// GetTodo retrieves a todo by ID
func (s *todoServiceImpl) GetTodo(id int) (*model.Todo, error) {
	return s.repo.GetByID(id)
}

// GetAllTodos retrieves all todos
func (s *todoServiceImpl) GetAllTodos() ([]*model.Todo, error) {
	return s.repo.GetAll()
}

// UpdateTodo updates an existing todo
func (s *todoServiceImpl) UpdateTodo(id int, title, description string, completed bool) (*model.Todo, error) {
	return s.repo.Update(id, title, description, completed)
}

// DeleteTodo removes a todo by ID
func (s *todoServiceImpl) DeleteTodo(id int) error {
	return s.repo.Delete(id)
}

// FormatTodoForResponse formats a todo for API response (converts time.Time to string)
func FormatTodoForResponse(todo *model.Todo) map[string]interface{} {
	return map[string]interface{}{
		"id":          todo.ID,
		"title":       todo.Title,
		"description": todo.Description,
		"completed":   todo.Completed,
		"created_at":  todo.CreatedAt.Format(time.DateTime),
		"updated_at":  todo.UpdatedAt.Format(time.DateTime),
	}
}

// FormatTodosForResponse formats multiple todos for API response
func FormatTodosForResponse(todos []*model.Todo) []map[string]interface{} {
	formatted := make([]map[string]interface{}, len(todos))
	for i, todo := range todos {
		formatted[i] = FormatTodoForResponse(todo)
	}
	return formatted
}
