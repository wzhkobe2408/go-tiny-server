package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-tiny-server/model"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// MockTodoService is a mock implementation of TodoService for testing
type MockTodoService struct {
	todos  map[uint]*model.Todo
	nextID uint
}

// NewMockTodoService creates a new mock todo service
func NewMockTodoService() *MockTodoService {
	return &MockTodoService{
		todos:  make(map[uint]*model.Todo),
		nextID: 1,
	}
}

// CreateTodo mocks the CreateTodo method
func (m *MockTodoService) CreateTodo(title, description string) (*model.Todo, error) {
	todo := &model.Todo{
		ID:          m.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
	}
	m.todos[m.nextID] = todo
	m.nextID++
	return todo, nil
}

// GetTodo mocks the GetTodo method
func (m *MockTodoService) GetTodo(id int) (*model.Todo, error) {
	todo, exists := m.todos[uint(id)]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}
	return todo, nil
}

// GetAllTodos mocks the GetAllTodos method
func (m *MockTodoService) GetAllTodos() ([]*model.Todo, error) {
	todos := make([]*model.Todo, 0, len(m.todos))
	for _, todo := range m.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

// UpdateTodo mocks the UpdateTodo method
func (m *MockTodoService) UpdateTodo(id int, title, description string, completed bool) (*model.Todo, error) {
	todo, exists := m.todos[uint(id)]
	if !exists {
		return nil, gorm.ErrRecordNotFound
	}
	todo.Title = title
	todo.Description = description
	todo.Completed = completed
	return todo, nil
}

// DeleteTodo mocks the DeleteTodo method
func (m *MockTodoService) DeleteTodo(id int) error {
	_, exists := m.todos[uint(id)]
	if exists {
		delete(m.todos, uint(id))
		return nil
	}
	return gorm.ErrRecordNotFound
}

// TestNewTodoHandler tests the NewTodoHandler function
func TestNewTodoHandler(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	if handler == nil {
		t.Fatal("Expected handler to be created, got nil")
	}

	if handler.todoService != mockService {
		t.Error("Expected handler to use the provided service")
	}
}

// TestCreateTodo tests the CreateTodo handler
func TestCreateTodo(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		expectedStatus int
		expectedTitle  string
	}{
		{
			name: "Valid todo creation",
			requestBody: map[string]interface{}{
				"title":       "Test Todo",
				"description": "Test Description",
			},
			expectedStatus: http.StatusCreated,
			expectedTitle:  "Test Todo",
		},
		{
			name: "Empty title",
			requestBody: map[string]interface{}{
				"title":       "",
				"description": "Test Description",
			},
			expectedStatus: http.StatusBadRequest,
			expectedTitle:  "",
		},
		{
			name: "Missing title",
			requestBody: map[string]interface{}{
				"description": "Test Description",
			},
			expectedStatus: http.StatusBadRequest,
			expectedTitle:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := NewMockTodoService()
			handler := NewTodoHandler(mockService)

			// Create request body
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/todos", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Call handler
			handler.CreateTodo(w, req)

			// Check status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// If successful, check response
			if tt.expectedStatus == http.StatusCreated {
				if w.Header().Get("Content-Type") != "application/json" {
					t.Error("Expected Content-Type to be application/json")
				}

				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if response["title"] != tt.expectedTitle {
					t.Errorf("Expected title %s, got %s", tt.expectedTitle, response["title"])
				}

				if response["id"] == nil {
					t.Error("Expected todo to have an ID")
				}
			}
		})
	}
}

// TestGetTodo tests the GetTodo handler
func TestGetTodo(t *testing.T) {
	tests := []struct {
		name           string
		todoID         string
		setupMock      func(*MockTodoService)
		expectedStatus int
		expectedExists bool
	}{
		{
			name:   "Valid todo ID",
			todoID: "1",
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Test Todo", "Test Description")
			},
			expectedStatus: http.StatusOK,
			expectedExists: true,
		},
		{
			name:           "Invalid todo ID",
			todoID:         "invalid",
			setupMock:      func(m *MockTodoService) {},
			expectedStatus: http.StatusBadRequest,
			expectedExists: false,
		},
		{
			name:   "Non-existent todo ID",
			todoID: "999",
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Test Todo", "Test Description")
			},
			expectedStatus: http.StatusNotFound,
			expectedExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := NewMockTodoService()
			tt.setupMock(mockService)
			handler := NewTodoHandler(mockService)

			// Create request with URL variables
			req := httptest.NewRequest("GET", "/todos/"+tt.todoID, nil)
			vars := map[string]string{"id": tt.todoID}
			req = mux.SetURLVars(req, vars)

			// Create response recorder
			w := httptest.NewRecorder()

			// Call handler
			handler.GetTodo(w, req)

			// Check status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// If successful, check response
			if tt.expectedStatus == http.StatusOK {
				if w.Header().Get("Content-Type") != "application/json" {
					t.Error("Expected Content-Type to be application/json")
				}

				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if response["id"] == nil {
					t.Error("Expected todo to have an ID")
				}
			}
		})
	}
}

// TestGetAllTodos tests the GetAllTodos handler
func TestGetAllTodos(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	// Create some test todos
	mockService.CreateTodo("Todo 1", "Description 1")
	mockService.CreateTodo("Todo 2", "Description 2")

	// Create request
	req := httptest.NewRequest("GET", "/todos", nil)

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	handler.GetAllTodos(w, req)

	// Check status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Check headers
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("Expected Content-Type to be application/json")
	}

	// Check response body
	var response []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Expected 2 todos, got %d", len(response))
	}
}

// TestUpdateTodo tests the UpdateTodo handler
func TestUpdateTodo(t *testing.T) {
	tests := []struct {
		name           string
		todoID         string
		requestBody    map[string]interface{}
		setupMock      func(*MockTodoService)
		expectedStatus int
	}{
		{
			name:   "Valid update",
			todoID: "1",
			requestBody: map[string]interface{}{
				"title":       "Updated Todo",
				"description": "Updated Description",
				"completed":   true,
			},
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Original Todo", "Original Description")
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "Empty title",
			todoID: "1",
			requestBody: map[string]interface{}{
				"title":       "",
				"description": "Updated Description",
				"completed":   true,
			},
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Original Todo", "Original Description")
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Invalid todo ID",
			todoID: "invalid",
			requestBody: map[string]interface{}{
				"title":       "Updated Todo",
				"description": "Updated Description",
				"completed":   true,
			},
			setupMock:      func(m *MockTodoService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Non-existent todo ID",
			todoID: "999",
			requestBody: map[string]interface{}{
				"title":       "Updated Todo",
				"description": "Updated Description",
				"completed":   true,
			},
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Original Todo", "Original Description")
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := NewMockTodoService()
			tt.setupMock(mockService)
			handler := NewTodoHandler(mockService)

			// Create request body
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("PUT", "/todos/"+tt.todoID, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			vars := map[string]string{"id": tt.todoID}
			req = mux.SetURLVars(req, vars)

			// Create response recorder
			w := httptest.NewRecorder()

			// Call handler
			handler.UpdateTodo(w, req)

			// Check status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// If successful, check response
			if tt.expectedStatus == http.StatusOK {
				if w.Header().Get("Content-Type") != "application/json" {
					t.Error("Expected Content-Type to be application/json")
				}

				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if response["title"] != tt.requestBody["title"] {
					t.Errorf("Expected title %s, got %s", tt.requestBody["title"], response["title"])
				}
			}
		})
	}
}

// TestDeleteTodo tests the DeleteTodo handler
func TestDeleteTodo(t *testing.T) {
	tests := []struct {
		name           string
		todoID         string
		setupMock      func(*MockTodoService)
		expectedStatus int
	}{
		{
			name:   "Valid deletion",
			todoID: "1",
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Test Todo", "Test Description")
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "Invalid todo ID",
			todoID:         "invalid",
			setupMock:      func(m *MockTodoService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Non-existent todo ID",
			todoID: "999",
			setupMock: func(m *MockTodoService) {
				m.CreateTodo("Test Todo", "Test Description")
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := NewMockTodoService()
			tt.setupMock(mockService)
			handler := NewTodoHandler(mockService)

			// Create request with URL variables
			req := httptest.NewRequest("DELETE", "/todos/"+tt.todoID, nil)
			vars := map[string]string{"id": tt.todoID}
			req = mux.SetURLVars(req, vars)

			// Create response recorder
			w := httptest.NewRecorder()

			// Call handler
			handler.DeleteTodo(w, req)

			// Check status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

// TestCreateTodoWithInvalidJSON tests CreateTodo with invalid JSON
func TestCreateTodoWithInvalidJSON(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	// Create request with invalid JSON
	req := httptest.NewRequest("POST", "/todos", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	handler.CreateTodo(w, req)

	// Check status code
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestUpdateTodoWithInvalidJSON tests UpdateTodo with invalid JSON
func TestUpdateTodoWithInvalidJSON(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	// Create a todo first
	mockService.CreateTodo("Test Todo", "Test Description")

	// Create request with invalid JSON
	req := httptest.NewRequest("PUT", "/todos/1", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	vars := map[string]string{"id": "1"}
	req = mux.SetURLVars(req, vars)

	// Create response recorder
	w := httptest.NewRecorder()

	// Call handler
	handler.UpdateTodo(w, req)

	// Check status code
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
