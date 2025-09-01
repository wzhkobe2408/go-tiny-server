package model

import (
	"time"

	"gorm.io/gorm"
)

// Todo represents a todo item in the database
type Todo struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string    `json:"title" gorm:"size:255;not null"`
	Description string    `json:"description" gorm:"type:text"`
	Completed   bool      `json:"completed" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for the Todo model
func (Todo) TableName() string {
	return "todos"
}

// 注意：数据库迁移现在由 config/migration.go 统一管理

// TodoRepository defines the interface for todo database operations
type TodoRepository interface {
	Create(title, description string) (*Todo, error)
	GetByID(id int) (*Todo, error)
	GetAll() ([]*Todo, error)
	Update(id int, title, description string, completed bool) (*Todo, error)
	Delete(id int) error
}

// todoRepository implements TodoRepository
type todoRepository struct {
	db *gorm.DB
}

// NewTodoRepository creates a new todo repository
func NewTodoRepository(db *gorm.DB) TodoRepository {
	return &todoRepository{db: db}
}

// Create adds a new todo to the database
func (r *todoRepository) Create(title, description string) (*Todo, error) {
	todo := &Todo{
		Title:       title,
		Description: description,
		Completed:   false,
	}

	err := r.db.Create(todo).Error
	if err != nil {
		return nil, err
	}

	return todo, nil
}

// GetByID retrieves a todo by ID
func (r *todoRepository) GetByID(id int) (*Todo, error) {
	var todo Todo
	err := r.db.First(&todo, id).Error
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

// GetAll retrieves all todos
func (r *todoRepository) GetAll() ([]*Todo, error) {
	var todos []*Todo
	err := r.db.Order("created_at DESC").Find(&todos).Error
	if err != nil {
		return nil, err
	}

	return todos, nil
}

// Update updates an existing todo
func (r *todoRepository) Update(id int, title, description string, completed bool) (*Todo, error) {
	var todo Todo
	err := r.db.First(&todo, id).Error
	if err != nil {
		return nil, err
	}

	// Update fields
	todo.Title = title
	todo.Description = description
	todo.Completed = completed

	err = r.db.Save(&todo).Error
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

// Delete removes a todo by ID
func (r *todoRepository) Delete(id int) error {
	return r.db.Delete(&Todo{}, id).Error
}
